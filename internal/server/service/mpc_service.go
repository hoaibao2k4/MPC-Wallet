package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"

	"github.com/coinbase/cb-mpc-go/internal/mpcpb"
	"github.com/coinbase/cb-mpc-go/internal/server/config"
	"github.com/coinbase/cb-mpc-go/internal/server/entity"
	"github.com/coinbase/cb-mpc-go/internal/server/repo"
	"github.com/coinbase/cb-mpc-go/internal/transport"
	"github.com/coinbase/cb-mpc-go/pkg/mpc"
	"github.com/ethereum/go-ethereum/crypto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// SessionManager tracks active MPC relay sessions so incoming peer connections
// can be routed to the correct ClusterTransport instance.
type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*transport.ClusterTransport
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*transport.ClusterTransport),
	}
}

func (sm *SessionManager) Register(sessionID string, ct *transport.ClusterTransport) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.sessions[sessionID] = ct
}

func (sm *SessionManager) Get(sessionID string) (*transport.ClusterTransport, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	ct, ok := sm.sessions[sessionID]
	return ct, ok
}

func (sm *SessionManager) Remove(sessionID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.sessions, sessionID)
}

type MpcService struct {
	repo       repo.KeyRepository
	cfg        *config.AppConfig
	SessionMgr *SessionManager
}

func NewMpcService(repo repo.KeyRepository, cfg *config.AppConfig) *MpcService {
	return &MpcService{
		repo:       repo,
		cfg:        cfg,
		SessionMgr: NewSessionManager(),
	}
}

func generateUUID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// getNodeIndex returns the 0-based index of this node in the 2-party cluster.
func (s *MpcService) getNodeIndex() int {
	switch s.cfg.NodeID {
	case "node_1":
		return 0
	case "node_2":
		return 1
	default:
		return 0
	}
}

// getPartyNames returns stable unique party names for the 2-node cluster.
func (s *MpcService) getPartyNames() []string {
	return []string{
		"mpc-node-uuid-001",
		"mpc-node-uuid-002",
	}
}

// getPeerAddrs returns a map of party index -> peer gRPC address.
func (s *MpcService) getPeerAddrs() map[int]string {
	if s.cfg.PeerServers == "" {
		return nil
	}
	peers := strings.Split(s.cfg.PeerServers, ",")
	selfIdx := s.getNodeIndex()
	addrs := make(map[int]string)

	peerIdx := 0
	for i := 0; i < 2; i++ {
		if i == selfIdx {
			continue
		}
		if peerIdx < len(peers) {
			addrs[i] = peers[peerIdx]
		}
		peerIdx++
	}
	return addrs
}

// SplitHDPath splits a full BIP32 path like m/44'/60'/0'/0/0 into hardened and non-hardened index lists.
func SplitHDPath(fullPath string) ([]uint32, [][]uint32, error) {
	fullPath = strings.TrimPrefix(fullPath, "m/")
	if fullPath == "" {
		return []uint32{}, [][]uint32{{}}, nil
	}
	parts := strings.Split(fullPath, "/")
	hardened := make([]uint32, 0)
	nonHardened := make([]uint32, 0)

	for _, p := range parts {
		if p == "" {
			continue
		}
		var val uint64
		isHardened := false
		if strings.HasSuffix(p, "'") || strings.HasSuffix(p, "h") {
			isHardened = true
			p = p[:len(p)-1]
		}
		_, err := fmt.Sscanf(p, "%d", &val)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid path component %q: %v", p, err)
		}

		idx := uint32(val)
		if isHardened {
			idx |= 0x80000000
			if len(nonHardened) > 0 {
				return nil, nil, fmt.Errorf("hardened path component cannot follow non-hardened component")
			}
			hardened = append(hardened, idx)
		} else {
			nonHardened = append(nonHardened, idx)
		}
	}

	if len(nonHardened) == 0 {
		return hardened, [][]uint32{{}}, nil
	}
	return hardened, [][]uint32{nonHardened}, nil
}

// Execute2PartyDKG runs the 2-party DKG algorithm across 2 nodes.
func (s *MpcService) Execute2PartyDKG(ctx context.Context, userID, walletID string, curveType string) (string, string, error) {
	log.Printf("[%s] Starting 2-Party DKG for wallet %s...", s.cfg.NodeID, walletID)

	shareID, err := generateUUID()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate share ID: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()
	sessionID := fmt.Sprintf("dkg_%s_%s", walletID, shareID)

	peerAddrs := s.getPeerAddrs()
	ct, err := transport.NewClusterTransport(ctx, selfIdx, 2, sessionID, peerAddrs, []byte(curveType))
	if err != nil {
		return "", "", fmt.Errorf("failed to create cluster transport: %v", err)
	}
	defer ct.Close()

	s.SessionMgr.Register(sessionID, ct)
	defer s.SessionMgr.Remove(sessionID)

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: ct,
	}

	var keyBlob []byte
	if curveType == "ed25519" {
		keyBlob, err = mpc.EdDSA2PDKG(ctx, job, mpc.CurveEd25519)
	} else {
		keyBlob, err = mpc.ECDSA2PDKG(ctx, job, mpc.CurveSecp256k1)
	}
	if err != nil {
		return "", "", fmt.Errorf("2-Party DKG algorithm failed: %v", err)
	}

	var address string
	if curveType == "ed25519" {
		pubKeyCompressed, err := mpc.EdDSA2PGetPublicKeyCompressed(keyBlob)
		if err != nil {
			return "", "", fmt.Errorf("failed to extract ed25519 public key: %v", err)
		}
		address = hex.EncodeToString(pubKeyCompressed)
	} else {
		pubKeyCompressed, err := mpc.ECDSA2PGetPublicKeyCompressed(keyBlob)
		if err != nil {
			return "", "", fmt.Errorf("failed to extract public key: %v", err)
		}
		pubKeyECDSA, err := crypto.DecompressPubkey(pubKeyCompressed)
		if err != nil {
			return "", "", fmt.Errorf("failed to decompress public key: %v", err)
		}
		address = crypto.PubkeyToAddress(*pubKeyECDSA).Hex()
	}

	user := &entity.User{ID: userID, Username: userID}
	wallet := &entity.Wallet{
		ID:        walletID,
		UserID:    userID,
		Address:   address,
		CurveType: curveType,
		Status:    "ACTIVE",
	}
	serverKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   shareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: curveType,
		KeyBlob:   keyBlob,
	}

	if err := s.repo.SaveKey(user, wallet, serverKey); err != nil {
		return "", "", fmt.Errorf("failed to persist key share: %v", err)
	}

	log.Printf("[%s] 2-Party DKG completed! Wallet: %s, ShareID: %s, Address: %s",
		s.cfg.NodeID, walletID, shareID, address)

	return shareID, address, nil
}

func (s *MpcService) Execute2PartyDKGParticipant(ctx context.Context, sessionID string, stream transport.MessageStream, curveType string) error {
	log.Printf("[%s] Joining 2-Party DKG session: %s", s.cfg.NodeID, sessionID)

	parts := strings.SplitN(sessionID, "_", 3)
	if len(parts) < 3 {
		return fmt.Errorf("invalid DKG session ID format: %s", sessionID)
	}
	walletID := parts[1]
	shareID := parts[2]

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()

	grpcTransport := transport.NewGRPCTransport(ctx, stream, selfIdx, 2)
	defer grpcTransport.Close()

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: grpcTransport,
	}

	var keyBlob []byte
	var err error
	if curveType == "ed25519" {
		keyBlob, err = mpc.EdDSA2PDKG(ctx, job, mpc.CurveEd25519)
	} else {
		keyBlob, err = mpc.ECDSA2PDKG(ctx, job, mpc.CurveSecp256k1)
	}
	if err != nil {
		return fmt.Errorf("DKG participant failed: %v", err)
	}

	var address string
	if curveType == "ed25519" {
		pubKeyCompressed, err := mpc.EdDSA2PGetPublicKeyCompressed(keyBlob)
		if err != nil {
			return fmt.Errorf("failed to extract ed25519 public key: %v", err)
		}
		address = hex.EncodeToString(pubKeyCompressed)
	} else {
		pubKeyCompressed, err := mpc.ECDSA2PGetPublicKeyCompressed(keyBlob)
		if err != nil {
			return fmt.Errorf("failed to extract public key: %v", err)
		}
		pubKeyECDSA, err := crypto.DecompressPubkey(pubKeyCompressed)
		if err != nil {
			return fmt.Errorf("failed to decompress public key: %v", err)
		}
		address = crypto.PubkeyToAddress(*pubKeyECDSA).Hex()
	}

	user := &entity.User{ID: walletID, Username: walletID}
	wallet := &entity.Wallet{
		ID:        walletID,
		UserID:    walletID,
		Address:   address,
		CurveType: curveType,
		Status:    "ACTIVE",
	}
	serverKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   shareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: curveType,
		KeyBlob:   keyBlob,
	}

	if err := s.repo.SaveKey(user, wallet, serverKey); err != nil {
		return fmt.Errorf("failed to persist key share: %v", err)
	}

	log.Printf("[%s] DKG Participant saved key for wallet: %s, address: %s", s.cfg.NodeID, walletID, address)
	return nil
}

func (s *MpcService) Execute2PartySign(ctx context.Context, walletID, shareID string, payloadBytes []byte) ([]byte, []byte, error) {
	log.Printf("[%s] Starting 2-Party Sign for wallet %s, share %s...", s.cfg.NodeID, walletID, shareID)

	keyData, err := s.repo.LoadKey(walletID, shareID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load key share for signing: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()
	sessionID := fmt.Sprintf("sign_%s_%s", walletID, shareID)

	peerAddrs := s.getPeerAddrs()
	ct, err := transport.NewClusterTransport(ctx, selfIdx, 2, sessionID, peerAddrs, payloadBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create cluster transport: %v", err)
	}
	defer ct.Close()

	s.SessionMgr.Register(sessionID, ct)
	defer s.SessionMgr.Remove(sessionID)

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: ct,
	}

	var sig []byte
	var errSign error

	if keyData.CurveType == "ed25519" {
		sig, errSign = mpc.EdDSA2PSign(ctx, job, keyData.KeyBlob, payloadBytes)
	} else {
		hash := sha256.Sum256(payloadBytes)
		msgHash := hash[:]
		_, sig, errSign = mpc.ECDSA2PSign(ctx, job, keyData.KeyBlob, msgHash, nil)
	}
	if errSign != nil {
		return nil, nil, fmt.Errorf("2-Party Sign algorithm failed: %v", errSign)
	}

	var pubKeyCompressed []byte
	if keyData.CurveType == "ed25519" {
		pubKeyCompressed, err = mpc.EdDSA2PGetPublicKeyCompressed(keyData.KeyBlob)
	} else {
		pubKeyCompressed, err = mpc.ECDSA2PGetPublicKeyCompressed(keyData.KeyBlob)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("failed to extract public key: %v", err)
	}

	log.Printf("[%s] 2-Party Sign completed for wallet %s!", s.cfg.NodeID, walletID)
	return sig, pubKeyCompressed, nil
}

func (s *MpcService) Execute2PartySignParticipant(ctx context.Context, sessionID string, payloadBytes []byte, stream transport.MessageStream) error {
	log.Printf("[%s] Joining 2-Party Sign session: %s", s.cfg.NodeID, sessionID)

	parts := strings.SplitN(sessionID, "_", 3)
	if len(parts) < 3 {
		return fmt.Errorf("invalid Sign session ID format: %s", sessionID)
	}
	walletID := parts[1]
	shareID := parts[2]

	keyData, err := s.repo.LoadKey(walletID, shareID)
	if err != nil {
		return fmt.Errorf("failed to load key share for signing: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()

	grpcTransport := transport.NewGRPCTransport(ctx, stream, selfIdx, 2)
	defer grpcTransport.Close()

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: grpcTransport,
	}

	var errSign error
	if keyData.CurveType == "ed25519" {
		_, errSign = mpc.EdDSA2PSign(ctx, job, keyData.KeyBlob, payloadBytes)
	} else {
		hash := sha256.Sum256(payloadBytes)
		msgHash := hash[:]
		_, _, errSign = mpc.ECDSA2PSign(ctx, job, keyData.KeyBlob, msgHash, nil)
	}
	if errSign != nil {
		return fmt.Errorf("Sign participant failed: %v", errSign)
	}

	log.Printf("[%s] Sign participant completed for wallet %s", s.cfg.NodeID, walletID)
	return nil
}

func (s *MpcService) Execute2PartyRefresh(ctx context.Context, walletID, oldShareID string) (string, error) {
	log.Printf("[%s] Starting 2-Party Key Refresh for wallet %s (old share: %s)...",
		s.cfg.NodeID, walletID, oldShareID)

	existingKey, err := s.repo.LoadKey(walletID, oldShareID)
	if err != nil {
		return "", fmt.Errorf("failed to load existing key share: %v", err)
	}

	newShareID, err := generateUUID()
	if err != nil {
		return "", fmt.Errorf("failed to generate new share ID: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()
	sessionID := fmt.Sprintf("refresh_%s_%s_%s", walletID, oldShareID, newShareID)

	peerAddrs := s.getPeerAddrs()
	ct, err := transport.NewClusterTransport(ctx, selfIdx, 2, sessionID, peerAddrs, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create cluster transport: %v", err)
	}
	defer ct.Close()

	s.SessionMgr.Register(sessionID, ct)
	defer s.SessionMgr.Remove(sessionID)

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: ct,
	}

	var refreshedKeyBlob []byte
	if existingKey.CurveType == "ed25519" {
		refreshedKeyBlob, err = mpc.EdDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	} else {
		refreshedKeyBlob, err = mpc.ECDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	}
	if err != nil {
		return "", fmt.Errorf("2-Party Refresh algorithm failed: %v", err)
	}

	newKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   newShareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: existingKey.CurveType,
		KeyBlob:   refreshedKeyBlob,
	}
	if err := s.repo.SaveKeyShare(newKey); err != nil {
		return "", fmt.Errorf("failed to save refreshed key share: %v", err)
	}

	log.Printf("[%s] Key Refresh completed! Wallet: %s, NewShareID: %s (old: %s)",
		s.cfg.NodeID, walletID, newShareID, oldShareID)
	return newShareID, nil
}

func (s *MpcService) Execute2PartyRefreshParticipant(ctx context.Context, sessionID string, stream transport.MessageStream) error {
	log.Printf("[%s] Joining 2-Party Refresh session: %s", s.cfg.NodeID, sessionID)

	parts := strings.SplitN(sessionID, "_", 4)
	if len(parts) < 4 {
		return fmt.Errorf("invalid Refresh session ID format: %s", sessionID)
	}
	walletID := parts[1]
	oldShareID := parts[2]
	newShareID := parts[3]

	existingKey, err := s.repo.LoadKey(walletID, oldShareID)
	if err != nil {
		return fmt.Errorf("failed to load existing key share for refresh: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()

	grpcTransport := transport.NewGRPCTransport(ctx, stream, selfIdx, 2)
	defer grpcTransport.Close()

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: grpcTransport,
	}

	var refreshedKeyBlob []byte
	if existingKey.CurveType == "ed25519" {
		refreshedKeyBlob, err = mpc.EdDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	} else {
		refreshedKeyBlob, err = mpc.ECDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	}
	if err != nil {
		return fmt.Errorf("Refresh participant failed: %v", err)
	}

	newKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   newShareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: existingKey.CurveType,
		KeyBlob:   refreshedKeyBlob,
	}
	if err := s.repo.SaveKeyShare(newKey); err != nil {
		return fmt.Errorf("failed to save refreshed key share: %v", err)
	}

	log.Printf("[%s] Refresh participant completed for wallet %s, newShare %s", s.cfg.NodeID, walletID, newShareID)
	return nil
}

// ---- HD Keyset methods ----

func (s *MpcService) ExecuteHDDKG(ctx context.Context, userID, walletID string, curveType string) (string, string, error) {
	log.Printf("[%s] Starting 2-Party HD Keyset DKG for wallet %s...", s.cfg.NodeID, walletID)

	shareID, err := generateUUID()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate share ID: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()
	sessionID := fmt.Sprintf("hddkg_%s_%s", walletID, shareID)

	peerAddrs := s.getPeerAddrs()
	ct, err := transport.NewClusterTransport(ctx, selfIdx, 2, sessionID, peerAddrs, []byte(curveType))
	if err != nil {
		return "", "", fmt.Errorf("failed to create cluster transport: %v", err)
	}
	defer ct.Close()

	s.SessionMgr.Register(sessionID, ct)
	defer s.SessionMgr.Remove(sessionID)

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: ct,
	}

	var keysetBlob []byte
	if curveType == "ed25519" {
		keysetBlob, err = mpc.HDKeysetEdDSA2PDKG(ctx, job, mpc.CurveEd25519)
	} else {
		keysetBlob, err = mpc.HDKeysetECDSA2PDKG(ctx, job, mpc.CurveSecp256k1)
	}
	if err != nil {
		return "", "", fmt.Errorf("2-Party HD DKG algorithm failed: %v", err)
	}

	var rootPubKeyCompressed []byte
	if curveType == "ed25519" {
		rootPubKeyCompressed, err = mpc.HDKeysetEdDSA2PExtractRootPublicKeyCompressed(keysetBlob)
	} else {
		rootPubKeyCompressed, err = mpc.HDKeysetECDSA2PExtractRootPublicKeyCompressed(keysetBlob)
	}
	if err != nil {
		return "", "", fmt.Errorf("failed to extract root public key: %v", err)
	}

	var address string
	if curveType == "ed25519" {
		address = hex.EncodeToString(rootPubKeyCompressed)
	} else {
		pubKeyECDSA, err := crypto.DecompressPubkey(rootPubKeyCompressed)
		if err != nil {
			return "", "", fmt.Errorf("failed to decompress root public key: %v", err)
		}
		address = crypto.PubkeyToAddress(*pubKeyECDSA).Hex()
	}

	user := &entity.User{ID: userID, Username: userID}
	wallet := &entity.Wallet{
		ID:        walletID,
		UserID:    userID,
		Address:   address,
		CurveType: curveType + "_hd",
		Status:    "ACTIVE",
	}
	serverKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   shareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: curveType,
		KeyBlob:   keysetBlob,
	}

	if err := s.repo.SaveKey(user, wallet, serverKey); err != nil {
		return "", "", fmt.Errorf("failed to persist HD keyset: %v", err)
	}

	log.Printf("[%s] 2-Party HD Keyset DKG completed! Wallet: %s, ShareID: %s, RootPubKey: %s",
		s.cfg.NodeID, walletID, shareID, address)

	return shareID, address, nil
}

func (s *MpcService) ExecuteHDDKGParticipant(ctx context.Context, sessionID string, stream transport.MessageStream, curveType string) error {
	log.Printf("[%s] Joining 2-Party HD Keyset DKG session: %s", s.cfg.NodeID, sessionID)

	parts := strings.SplitN(sessionID, "_", 3)
	if len(parts) < 3 {
		return fmt.Errorf("invalid HD DKG session ID format: %s", sessionID)
	}
	walletID := parts[1]
	shareID := parts[2]

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()

	grpcTransport := transport.NewGRPCTransport(ctx, stream, selfIdx, 2)
	defer grpcTransport.Close()

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: grpcTransport,
	}

	var keysetBlob []byte
	var err error
	if curveType == "ed25519" {
		keysetBlob, err = mpc.HDKeysetEdDSA2PDKG(ctx, job, mpc.CurveEd25519)
	} else {
		keysetBlob, err = mpc.HDKeysetECDSA2PDKG(ctx, job, mpc.CurveSecp256k1)
	}
	if err != nil {
		return fmt.Errorf("HD DKG participant failed: %v", err)
	}

	var rootPubKeyCompressed []byte
	if curveType == "ed25519" {
		rootPubKeyCompressed, err = mpc.HDKeysetEdDSA2PExtractRootPublicKeyCompressed(keysetBlob)
	} else {
		rootPubKeyCompressed, err = mpc.HDKeysetECDSA2PExtractRootPublicKeyCompressed(keysetBlob)
	}
	if err != nil {
		return fmt.Errorf("failed to extract root public key: %v", err)
	}

	var address string
	if curveType == "ed25519" {
		address = hex.EncodeToString(rootPubKeyCompressed)
	} else {
		pubKeyECDSA, err := crypto.DecompressPubkey(rootPubKeyCompressed)
		if err != nil {
			return fmt.Errorf("failed to decompress root public key: %v", err)
		}
		address = crypto.PubkeyToAddress(*pubKeyECDSA).Hex()
	}

	user := &entity.User{ID: walletID, Username: walletID}
	wallet := &entity.Wallet{
		ID:        walletID,
		UserID:    walletID,
		Address:   address,
		CurveType: curveType + "_hd",
		Status:    "ACTIVE",
	}
	serverKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   shareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: curveType,
		KeyBlob:   keysetBlob,
	}

	if err := s.repo.SaveKey(user, wallet, serverKey); err != nil {
		return fmt.Errorf("failed to persist HD keyset: %v", err)
	}

	log.Printf("[%s] HD DKG Participant completed for wallet: %s, address: %s", s.cfg.NodeID, walletID, address)
	return nil
}

func (s *MpcService) ExecuteHDDerive(ctx context.Context, walletID, shareID, fullPath string) (string, string, error) {
	log.Printf("[%s] Starting 2-Party HD Derivation for wallet %s, share %s, path %s...",
		s.cfg.NodeID, walletID, shareID, fullPath)

	keysetKey, err := s.repo.LoadKey(walletID, shareID)
	if err != nil {
		return "", "", fmt.Errorf("failed to load HD keyset: %v", err)
	}

	hardened, nonHardened, err := SplitHDPath(fullPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse HD path: %v", err)
	}

	newShareID, err := generateUUID()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate new share ID: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()
	sessionID := fmt.Sprintf("hdderive_%s_%s_%s", walletID, shareID, newShareID)

	peerAddrs := s.getPeerAddrs()
	ct, err := transport.NewClusterTransport(ctx, selfIdx, 2, sessionID, peerAddrs, []byte(fullPath))
	if err != nil {
		return "", "", fmt.Errorf("failed to create cluster transport: %v", err)
	}
	defer ct.Close()

	s.SessionMgr.Register(sessionID, ct)
	defer s.SessionMgr.Remove(sessionID)

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: ct,
	}

	var derivedBlobs [][]byte
	var sidOut []byte

	if keysetKey.CurveType == "ed25519" {
		sidOut, derivedBlobs, err = mpc.HDKeysetEdDSA2PDeriveEdDSA2PKeys(ctx, job, keysetKey.KeyBlob, hardened, nonHardened, nil)
	} else {
		sidOut, derivedBlobs, err = mpc.HDKeysetECDSA2PDeriveECDSA2PKeys(ctx, job, keysetKey.KeyBlob, hardened, nonHardened, nil)
	}
	if err != nil {
		return "", "", fmt.Errorf("HD Derivation algorithm failed: %v", err)
	}

	if len(derivedBlobs) == 0 {
		return "", "", fmt.Errorf("no keys derived")
	}
	derivedKeyBlob := derivedBlobs[0]

	var address string
	if keysetKey.CurveType == "ed25519" {
		pubKeyCompressed, err := mpc.EdDSA2PGetPublicKeyCompressed(derivedKeyBlob)
		if err != nil {
			return "", "", fmt.Errorf("failed to extract public key: %v", err)
		}
		address = hex.EncodeToString(pubKeyCompressed)
	} else {
		pubKeyCompressed, err := mpc.ECDSA2PGetPublicKeyCompressed(derivedKeyBlob)
		if err != nil {
			return "", "", fmt.Errorf("failed to extract public key: %v", err)
		}
		pubKeyECDSA, err := crypto.DecompressPubkey(pubKeyCompressed)
		if err != nil {
			return "", "", fmt.Errorf("failed to decompress public key: %v", err)
		}
		address = crypto.PubkeyToAddress(*pubKeyECDSA).Hex()
	}

	// Save derived key as a separate key share
	derivedKey := &entity.ServerKey{
		WalletID:  walletID + "-" + hex.EncodeToString([]byte(fullPath)),
		ShareID:   newShareID,
		NodeID:    s.cfg.NodeID,
		SessionID: sidOut,
		CurveType: keysetKey.CurveType,
		KeyBlob:   derivedKeyBlob,
	}

	// Create a dummy user and derived wallet to satisfy foreign key constraint
	dummyUser := &entity.User{ID: "hd_user", Username: "hd_user"}
	derivedWallet := &entity.Wallet{
		ID:        derivedKey.WalletID,
		UserID:    dummyUser.ID,
		Address:   address,
		CurveType: keysetKey.CurveType,
		Status:    "ACTIVE",
	}

	if err := s.repo.SaveKey(dummyUser, derivedWallet, derivedKey); err != nil {
		return "", "", fmt.Errorf("failed to save derived key share: %v", err)
	}

	log.Printf("[%s] HD Derivation completed! Wallet: %s, DerivedShareID: %s, Address: %s",
		s.cfg.NodeID, walletID, newShareID, address)

	return newShareID, address, nil
}

func (s *MpcService) ExecuteHDDeriveParticipant(ctx context.Context, sessionID string, fullPathBytes []byte, stream transport.MessageStream) error {
	fullPath := string(fullPathBytes)
	log.Printf("[%s] Joining 2-Party HD Derivation session: %s for path %s", s.cfg.NodeID, sessionID, fullPath)

	parts := strings.SplitN(sessionID, "_", 4)
	if len(parts) < 4 {
		return fmt.Errorf("invalid HD Derivation session ID format: %s", sessionID)
	}
	walletID := parts[1]
	shareID := parts[2]
	newShareID := parts[3]

	keysetKey, err := s.repo.LoadKey(walletID, shareID)
	if err != nil {
		return fmt.Errorf("failed to load HD keyset: %v", err)
	}

	hardened, nonHardened, err := SplitHDPath(fullPath)
	if err != nil {
		return fmt.Errorf("failed to parse HD path: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()

	grpcTransport := transport.NewGRPCTransport(ctx, stream, selfIdx, 2)
	defer grpcTransport.Close()

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: grpcTransport,
	}

	var derivedBlobs [][]byte
	var sidOut []byte

	if keysetKey.CurveType == "ed25519" {
		sidOut, derivedBlobs, err = mpc.HDKeysetEdDSA2PDeriveEdDSA2PKeys(ctx, job, keysetKey.KeyBlob, hardened, nonHardened, nil)
	} else {
		sidOut, derivedBlobs, err = mpc.HDKeysetECDSA2PDeriveECDSA2PKeys(ctx, job, keysetKey.KeyBlob, hardened, nonHardened, nil)
	}
	if err != nil {
		return fmt.Errorf("HD Derivation participant failed: %v", err)
	}

	if len(derivedBlobs) == 0 {
		return fmt.Errorf("no keys derived on participant")
	}
	derivedKeyBlob := derivedBlobs[0]

	var address string
	if keysetKey.CurveType == "ed25519" {
		pubKeyCompressed, err := mpc.EdDSA2PGetPublicKeyCompressed(derivedKeyBlob)
		if err != nil {
			return fmt.Errorf("failed to extract public key: %v", err)
		}
		address = hex.EncodeToString(pubKeyCompressed)
	} else {
		pubKeyCompressed, err := mpc.ECDSA2PGetPublicKeyCompressed(derivedKeyBlob)
		if err != nil {
			return fmt.Errorf("failed to extract public key: %v", err)
		}
		pubKeyECDSA, err := crypto.DecompressPubkey(pubKeyCompressed)
		if err != nil {
			return fmt.Errorf("failed to decompress public key: %v", err)
		}
		address = crypto.PubkeyToAddress(*pubKeyECDSA).Hex()
	}

	derivedKey := &entity.ServerKey{
		WalletID:  walletID + "-" + hex.EncodeToString([]byte(fullPath)),
		ShareID:   newShareID,
		NodeID:    s.cfg.NodeID,
		SessionID: sidOut,
		CurveType: keysetKey.CurveType,
		KeyBlob:   derivedKeyBlob,
	}

	// Create a dummy user and derived wallet to satisfy foreign key constraint
	dummyUser := &entity.User{ID: "hd_user", Username: "hd_user"}
	derivedWallet := &entity.Wallet{
		ID:        derivedKey.WalletID,
		UserID:    dummyUser.ID,
		Address:   address, // participant also knows the address
		CurveType: keysetKey.CurveType,
		Status:    "ACTIVE",
	}

	if err := s.repo.SaveKey(dummyUser, derivedWallet, derivedKey); err != nil {
		return fmt.Errorf("failed to save derived key share: %v", err)
	}

	log.Printf("[%s] HD Derivation participant completed for path: %s", s.cfg.NodeID, fullPath)
	return nil
}

func (s *MpcService) ExecuteHDRefresh(ctx context.Context, walletID, oldShareID string) (string, error) {
	log.Printf("[%s] Starting HD Keyset Refresh for wallet %s...", s.cfg.NodeID, walletID)

	existingKey, err := s.repo.LoadKey(walletID, oldShareID)
	if err != nil {
		return "", fmt.Errorf("failed to load existing key share: %v", err)
	}

	newShareID, err := generateUUID()
	if err != nil {
		return "", fmt.Errorf("failed to generate new share ID: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()
	sessionID := fmt.Sprintf("hdrefresh_%s_%s_%s", walletID, oldShareID, newShareID)

	peerAddrs := s.getPeerAddrs()
	ct, err := transport.NewClusterTransport(ctx, selfIdx, 2, sessionID, peerAddrs, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create cluster transport: %v", err)
	}
	defer ct.Close()

	s.SessionMgr.Register(sessionID, ct)
	defer s.SessionMgr.Remove(sessionID)

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: ct,
	}

	var refreshedKeyBlob []byte
	if existingKey.CurveType == "ed25519" {
		refreshedKeyBlob, err = mpc.HDKeysetEdDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	} else {
		refreshedKeyBlob, err = mpc.HDKeysetECDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	}
	if err != nil {
		return "", fmt.Errorf("HD Keyset Refresh algorithm failed: %v", err)
	}

	newKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   newShareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: existingKey.CurveType,
		KeyBlob:   refreshedKeyBlob,
	}
	if err := s.repo.SaveKeyShare(newKey); err != nil {
		return "", fmt.Errorf("failed to save refreshed key share: %v", err)
	}

	log.Printf("[%s] HD Keyset Refresh completed! Wallet: %s, NewShareID: %s",
		s.cfg.NodeID, walletID, newShareID)
	return newShareID, nil
}

func (s *MpcService) ExecuteHDRefreshParticipant(ctx context.Context, sessionID string, stream transport.MessageStream) error {
	log.Printf("[%s] Joining 2-Party HD Keyset Refresh session: %s", s.cfg.NodeID, sessionID)

	parts := strings.SplitN(sessionID, "_", 4)
	if len(parts) < 4 {
		return fmt.Errorf("invalid HD Refresh session ID format: %s", sessionID)
	}
	walletID := parts[1]
	oldShareID := parts[2]
	newShareID := parts[3]

	existingKey, err := s.repo.LoadKey(walletID, oldShareID)
	if err != nil {
		return fmt.Errorf("failed to load existing key share for refresh: %v", err)
	}

	selfIdx := s.getNodeIndex()
	partyNames := s.getPartyNames()

	grpcTransport := transport.NewGRPCTransport(ctx, stream, selfIdx, 2)
	defer grpcTransport.Close()

	selfParty := mpc.TwoPartyP1
	if selfIdx == 1 {
		selfParty = mpc.TwoPartyP2
	}

	job := mpc.Job2P{
		Self:      selfParty,
		P1Name:    partyNames[0],
		P2Name:    partyNames[1],
		Transport: grpcTransport,
	}

	var refreshedKeyBlob []byte
	if existingKey.CurveType == "ed25519" {
		refreshedKeyBlob, err = mpc.HDKeysetEdDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	} else {
		refreshedKeyBlob, err = mpc.HDKeysetECDSA2PRefresh(ctx, job, existingKey.KeyBlob)
	}
	if err != nil {
		return fmt.Errorf("HD Refresh participant failed: %v", err)
	}

	newKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   newShareID,
		NodeID:    s.cfg.NodeID,
		SessionID: []byte(sessionID),
		CurveType: existingKey.CurveType,
		KeyBlob:   refreshedKeyBlob,
	}
	if err := s.repo.SaveKeyShare(newKey); err != nil {
		return fmt.Errorf("failed to save refreshed key share: %v", err)
	}

	log.Printf("[%s] HD Refresh participant completed for wallet %s, newShare %s", s.cfg.NodeID, walletID, newShareID)
	return nil
}

// ---- Legacy methods kept for backup compatibility ----

func (s *MpcService) ExecuteDKG(ctx context.Context, job mpc.Job2P, userID, walletID string) error {
	log.Printf("[Server Service] Executing 2P DKG algorithm for wallet %s...", walletID)

	keyBlob, err := mpc.ECDSA2PDKG(ctx, job, mpc.CurveSecp256k1)
	if err != nil {
		return fmt.Errorf("MPC DKG algorithm failed: %v", err)
	}

	pubKeyCompressed, err := mpc.ECDSA2PGetPublicKeyCompressed(keyBlob)
	if err != nil {
		return fmt.Errorf("failed to extract public key on server: %v", err)
	}
	pubKeyECDSA, err := crypto.DecompressPubkey(pubKeyCompressed)
	if err != nil {
		return fmt.Errorf("failed to decompress public key on server: %v", err)
	}
	ethAddress := crypto.PubkeyToAddress(*pubKeyECDSA)

	user := &entity.User{ID: userID, Username: userID}
	wallet := &entity.Wallet{
		ID: walletID, UserID: userID, Address: ethAddress.Hex(), Status: "ACTIVE",
	}
	serverKey := &entity.ServerKey{
		WalletID: walletID, ShareID: "2p_default", NodeID: "server", KeyBlob: keyBlob,
	}

	if err := s.repo.SaveKey(user, wallet, serverKey); err != nil {
		return fmt.Errorf("failed to persist server key share: %v", err)
	}

	log.Printf("[Server Service] 2P DKG complete for Wallet: %s, Address: %s", walletID, ethAddress.Hex())
	return nil
}

func (s *MpcService) ExecuteSign(ctx context.Context, job mpc.Job2P, walletID string, msgHash []byte) error {
	log.Printf("[Server Service] Loading key share for 2P signing wallet %s...", walletID)

	serverKey, err := s.repo.LoadKey(walletID, "2p_default")
	if err != nil {
		return fmt.Errorf("failed to load key share: %v", err)
	}

	if len(msgHash) == 0 {
		return fmt.Errorf("missing message hash for signing request")
	}

	_, _, err = mpc.ECDSA2PSign(ctx, job, serverKey.KeyBlob, msgHash, nil)
	if err != nil {
		return fmt.Errorf("MPC SIGN algorithm failed: %v", err)
	}

	log.Printf("[Server Service] 2P SIGN complete for Wallet: %s", walletID)
	return nil
}

// ---- Helper: Connect to peer and send a simple gRPC request ----

func (s *MpcService) sendToPeer(ctx context.Context, peerAddr string, req *mpcpb.MPCRequest) ([]byte, error) {
	conn, err := grpc.Dial(peerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := mpcpb.NewMPCServiceClient(conn)
	stream, err := client.SessionStream(ctx)
	if err != nil {
		return nil, err
	}
	defer stream.CloseSend()

	err = stream.Send(&mpcpb.MPCMessage{Request: req})
	if err != nil {
		return nil, err
	}

	res, err := stream.Recv()
	if err != nil {
		return nil, err
	}

	return res.Data, nil
}

// FormatSignatureRSV converts a DER signature + public key to [R, S, V] format
func FormatSignatureRSV(sigDER []byte, pubKeyCompressed []byte, msgHash []byte) ([]byte, error) {
	type ecdsaSignature struct {
		R, S *big.Int
	}
	var sig ecdsaSignature
	if _, err := asn1.Unmarshal(sigDER, &sig); err != nil {
		return nil, fmt.Errorf("failed to parse DER signature: %v", err)
	}

	signatureRSV := make([]byte, 65)
	sig.R.FillBytes(signatureRSV[0:32])
	sig.S.FillBytes(signatureRSV[32:64])

	pubKeyECDSA, err := crypto.DecompressPubkey(pubKeyCompressed)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress public key: %v", err)
	}
	ethAddress := crypto.PubkeyToAddress(*pubKeyECDSA)

	vID := byte(0)
	signatureRSV[64] = vID
	recoveredPub, err := crypto.SigToPub(msgHash, signatureRSV)
	if err != nil || crypto.PubkeyToAddress(*recoveredPub) != ethAddress {
		vID = 1
		signatureRSV[64] = vID
	}

	return signatureRSV, nil
}

// GetFirstShareID returns the first share_id for a wallet (the original DKG share)
func (s *MpcService) GetFirstShareID(walletID string) (string, error) {
	shareIDs, err := s.repo.ListShareIDs(walletID)
	if err != nil || len(shareIDs) == 0 {
		return "", fmt.Errorf("no shares found for wallet %s", walletID)
	}
	return shareIDs[0], nil
}

// GetLatestShareID returns the most recent share_id (the co-signer share)
func (s *MpcService) GetLatestShareID(walletID string) (string, error) {
	shareIDs, err := s.repo.ListShareIDs(walletID)
	if err != nil || len(shareIDs) == 0 {
		return "", fmt.Errorf("no shares found for wallet %s", walletID)
	}
	return shareIDs[len(shareIDs)-1], nil
}

// ListShareIDs returns all share IDs for a wallet
func (s *MpcService) ListShareIDs(walletID string) ([]string, error) {
	return s.repo.ListShareIDs(walletID)
}

var _ json.Marshaler = (*json.RawMessage)(nil)
