package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/coinbase/cb-mpc-go/internal/mpcpb"
	"github.com/coinbase/cb-mpc-go/internal/server/service"
	"github.com/coinbase/cb-mpc-go/internal/transport"
	"github.com/coinbase/cb-mpc-go/pkg/mpc"
)

type MpcGrpcController struct {
	mpcpb.UnimplementedMPCServiceServer
	mpcService *service.MpcService
}

func NewMpcGrpcController(mpcService *service.MpcService) *MpcGrpcController {
	return &MpcGrpcController{
		mpcService: mpcService,
	}
}

func (s *MpcGrpcController) SessionStream(stream mpcpb.MPCService_SessionStreamServer) error {
	// 1. Receive the first message to extract Session Type & User ID
	firstMsg, err := stream.Recv()
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to receive first stream message: %v", err)
	}

	req := firstMsg.Request
	if req == nil {
		return fmt.Errorf("first message does not contain MPCRequest")
	}

	// 2. Parse UserID and WalletID from the request payload
	userID := req.UserId
	walletID := req.UserId
	if strings.Contains(req.UserId, ":") {
		parts := strings.Split(req.UserId, ":")
		userID = parts[0]
		walletID = parts[1]
	}

	log.Printf("[Server gRPC Controller] Initiating session [%s] for User: %s, Wallet: %s",
		req.SessionType, userID, walletID)

	switch req.SessionType {

	// ---- Legacy 2-Party Sessions (backward compatibility) ----
	case "DKG":
		t := transport.NewGRPCTransport(stream.Context(), stream, int(mpc.TwoPartyP2), 2)
		defer t.Close()
		job := mpc.Job2P{
			Self:      mpc.TwoPartyP2,
			P1Name:    "client",
			P2Name:    "server",
			Transport: t,
		}
		return s.mpcService.ExecuteDKG(stream.Context(), job, userID, walletID)

	case "SIGN":
		t := transport.NewGRPCTransport(stream.Context(), stream, int(mpc.TwoPartyP2), 2)
		defer t.Close()
		job := mpc.Job2P{
			Self:      mpc.TwoPartyP2,
			P1Name:    "client",
			P2Name:    "server",
			Transport: t,
		}
		return s.mpcService.ExecuteSign(stream.Context(), job, walletID, req.MsgHash)

	// ---- New 3-Party Sessions ----
	case "3PARTY_DKG":
		// Client requests the coordinator to run 3-party DKG
		shareID, ethAddress, err := s.mpcService.Execute3PartyDKG(stream.Context(), userID, walletID, "secp256k1")
		if err != nil {
			return err
		}

		payload := struct {
			ShareID string `json:"share_id"`
			Address string `json:"address"`
		}{
			ShareID: shareID,
			Address: ethAddress,
		}
		data, _ := json.Marshal(payload)
		return stream.Send(&mpcpb.MPCMessage{Data: data})

	case "3PARTY_REFRESH":
		// Client requests the coordinator to run a key refresh (assign co-signer)
		// req.UserId contains walletID, req.MsgHash contains oldShareID as bytes
		oldShareID := string(req.MsgHash)
		if oldShareID == "" {
			// Use the first share if not specified
			var err error
			oldShareID, err = s.mpcService.GetFirstShareID(walletID)
			if err != nil {
				return err
			}
		}

		newShareID, err := s.mpcService.Execute3PartyRefresh(stream.Context(), walletID, oldShareID)
		if err != nil {
			return err
		}

		payload := struct {
			NewShareID string `json:"new_share_id"`
		}{NewShareID: newShareID}
		data, _ := json.Marshal(payload)
		return stream.Send(&mpcpb.MPCMessage{Data: data})

	case "3PARTY_SIGN":
		// Client requests the coordinator to run 3-party signing
		shareID := string(firstMsg.Data)
		if shareID == "" {
			// Use the latest share if not specified
			var err error
			shareID, err = s.mpcService.GetLatestShareID(walletID)
			if err != nil {
				return err
			}
		}

		sigDER, pubKey, err := s.mpcService.Execute3PartySign(stream.Context(), walletID, shareID, req.MsgHash)
		if err != nil {
			return err
		}

		payload := struct {
			Signature []byte `json:"signature"`
			PublicKey []byte `json:"public_key"`
		}{
			Signature: sigDER,
			PublicKey: pubKey,
		}
		data, _ := json.Marshal(payload)
		return stream.Send(&mpcpb.MPCMessage{Data: data})

	// ---- P2P Relay Sessions (called by peer nodes during MPC algorithms) ----
	case "MPC_RELAY":
		// A peer node opened a stream to participate in an MPC session.
		// sessionID is in req.UserId, sender index is in req.MsgHash
		sessionID := req.UserId
		senderIdx := 0
		if len(req.MsgHash) > 0 {
			fmt.Sscanf(string(req.MsgHash), "%d", &senderIdx)
		}

		// Determine session type from sessionID prefix
		if strings.HasPrefix(sessionID, "dkg_") {
			curveType := string(firstMsg.Data)
			if curveType == "" {
				curveType = "secp256k1" // Default for backward compatibility
			}
			return s.mpcService.ExecuteDKGParticipant(stream.Context(), sessionID, stream, curveType)
		} else if strings.HasPrefix(sessionID, "refresh_") {
			return s.mpcService.ExecuteRefreshParticipant(stream.Context(), sessionID, stream)
		} else if strings.HasPrefix(sessionID, "sign_") {
			return s.mpcService.ExecuteSignParticipant(stream.Context(), sessionID, firstMsg.Data, stream)
		}

		return fmt.Errorf("unknown MPC_RELAY session: %s", sessionID)

	case "LIST_SHARES":
		// Return all share IDs for a wallet
		shareIDs, err := s.mpcService.ListShareIDs(walletID)
		if err != nil {
			return err
		}
		data, _ := json.Marshal(shareIDs)
		return stream.Send(&mpcpb.MPCMessage{Data: data})

	case "RESTORE_SHARE":
		shareID := string(req.MsgHash)
		if shareID == "" {
			return fmt.Errorf("share_id is required for restore")
		}
		if err := s.mpcService.RestoreKeyShare(walletID, shareID); err != nil {
			return err
		}
		data, _ := json.Marshal(map[string]string{"status": "success"})
		return stream.Send(&mpcpb.MPCMessage{Data: data})

	default:
		return fmt.Errorf("unsupported session type: %s", req.SessionType)
	}
}
