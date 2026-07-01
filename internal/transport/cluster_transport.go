package transport

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/coinbase/cb-mpc-go/internal/mpcpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ClusterTransport implements mpc.Transport for multi-party protocols across
// distributed gRPC nodes. Each node opens a bidirectional stream to every other
// node and routes MPC protocol messages through those streams.
type ClusterTransport struct {
	self       int // This node's index (0, 1, or 2)
	partyCount int
	sessionID  string

	// Connections to other nodes initiated by this node
	peerStreams map[int]mpcpb.MPCService_SessionStreamClient
	peerConns   map[int]*grpc.ClientConn

	// Channels to receive messages from peers
	inboxes map[int]chan []byte
	mu      sync.Mutex
	writeMu sync.Mutex // Protects concurrent writes to gRPC streams

	// localStream is the stream from the coordinator that initiated this session
	// Used by non-coordinator nodes to receive messages from the coordinator
	localStream MessageStream

	cancel context.CancelFunc
}

// NewClusterTransport creates a transport that connects this node (selfIndex)
// to all peer nodes via gRPC streams. peerAddrs maps party index -> "host:port".
// The sessionID is sent as the first message to each peer so they can correlate streams.
func NewClusterTransport(
	ctx context.Context,
	selfIndex int,
	partyCount int,
	sessionID string,
	peerAddrs map[int]string,
	handshakeData []byte,
) (*ClusterTransport, error) {
	ctx, cancel := context.WithCancel(ctx)

	ct := &ClusterTransport{
		self:        selfIndex,
		partyCount:  partyCount,
		sessionID:   sessionID,
		peerStreams:  make(map[int]mpcpb.MPCService_SessionStreamClient),
		peerConns:   make(map[int]*grpc.ClientConn),
		inboxes:     make(map[int]chan []byte),
		cancel:      cancel,
	}

	// Create inbox channels for each other party
	for i := 0; i < partyCount; i++ {
		if i != selfIndex {
			ct.inboxes[i] = make(chan []byte, 200)
		}
	}

	// Step 1: Connect and open streams to all peers
	for peerIdx, addr := range peerAddrs {
		if peerIdx == selfIndex {
			continue
		}

		conn, err := grpc.DialContext(ctx, addr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithBlock(),
			grpc.WithTimeout(10*time.Second),
		)
		if err != nil {
			cancel()
			ct.closeConns()
			return nil, fmt.Errorf("failed to connect to peer %d at %s: %v", peerIdx, addr, err)
		}
		ct.peerConns[peerIdx] = conn

		client := mpcpb.NewMPCServiceClient(conn)
		stream, err := client.SessionStream(ctx)
		if err != nil {
			cancel()
			ct.closeConns()
			return nil, fmt.Errorf("failed to open stream to peer %d: %v", peerIdx, err)
		}
		ct.peerStreams[peerIdx] = stream
	}

	// Step 2: Send handshakes and start readers ONLY AFTER all streams are established
	// This prevents a peer from starting and sending a message to another peer
	// before we have established a connection to that other peer.
	for peerIdx, stream := range ct.peerStreams {
		err := stream.Send(&mpcpb.MPCMessage{
			Request: &mpcpb.MPCRequest{
				UserId:      sessionID,
				SessionType: "MPC_RELAY",
				MsgHash:     []byte(fmt.Sprintf("%d", selfIndex)),
			},
			Data: handshakeData,
		})
		if err != nil {
			cancel()
			ct.closeConns()
			return nil, fmt.Errorf("failed to send handshake to peer %d: %v", peerIdx, err)
		}

		// Start reading from each peer stream
		go ct.readFromPeer(ctx, peerIdx, stream)
	}

	return ct, nil
}

// AttachLocalStream attaches an incoming gRPC stream (from a peer that connected to us)
// and starts reading MPC messages from it.
func (ct *ClusterTransport) AttachLocalStream(ctx context.Context, senderIndex int, stream MessageStream) {
	ct.mu.Lock()
	if _, ok := ct.inboxes[senderIndex]; !ok {
		ct.inboxes[senderIndex] = make(chan []byte, 200)
	}
	ct.localStream = stream
	ct.mu.Unlock()

	go ct.readFromLocal(ctx, senderIndex, stream)
}

func (ct *ClusterTransport) readFromPeer(ctx context.Context, peerIdx int, stream mpcpb.MPCService_SessionStreamClient) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := stream.Recv()
			if err != nil {
				log.Printf("[ClusterTransport] Peer %d stream read error: %v", peerIdx, err)
				return
			}

			receiver := int(msg.Receiver)
			if receiver == ct.self {
				// Message is for us
				ct.mu.Lock()
				ch, ok := ct.inboxes[int(msg.Sender)]
				ct.mu.Unlock()

				if ok && msg.Data != nil {
					ch <- msg.Data
				}
			} else {
				// Message is for someone else, route it!
				ct.mu.Lock()
				outStream, ok := ct.peerStreams[receiver]
				ct.mu.Unlock()

				if ok {
					ct.writeMu.Lock()
					_ = outStream.Send(msg)
					ct.writeMu.Unlock()
				}
			}
		}
	}
}

func (ct *ClusterTransport) readFromLocal(ctx context.Context, senderIndex int, stream MessageStream) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := stream.Recv()
			if err != nil {
				return
			}

			ct.mu.Lock()
			ch, ok := ct.inboxes[senderIndex]
			ct.mu.Unlock()

			if ok && msg.Data != nil {
				ch <- msg.Data
			}
		}
	}
}

// Send implements mpc.Transport - sends a message to a specific party
func (ct *ClusterTransport) Send(ctx context.Context, toParty int, data []byte) error {
	ct.mu.Lock()
	stream, ok := ct.peerStreams[toParty]
	ct.mu.Unlock()

	if ok {
		// We have an outbound stream to this peer
		ct.writeMu.Lock()
		defer ct.writeMu.Unlock()
		return stream.Send(&mpcpb.MPCMessage{
			Sender:   int32(ct.self),
			Receiver: int32(toParty),
			Data:     data,
		})
	}

	// Try local stream (for messages back to the node that connected to us)
	ct.mu.Lock()
	localStream := ct.localStream
	ct.mu.Unlock()

	if localStream != nil {
		ct.writeMu.Lock()
		defer ct.writeMu.Unlock()
		return localStream.Send(&mpcpb.MPCMessage{
			Sender:   int32(ct.self),
			Receiver: int32(toParty),
			Data:     data,
		})
	}

	return fmt.Errorf("no stream available to party %d", toParty)
}

// Receive implements mpc.Transport - blocks until a message from fromParty arrives
func (ct *ClusterTransport) Receive(ctx context.Context, fromParty int) ([]byte, error) {
	ct.mu.Lock()
	ch, ok := ct.inboxes[fromParty]
	ct.mu.Unlock()

	if !ok {
		return nil, fmt.Errorf("no inbox for party %d", fromParty)
	}

	select {
	case data := <-ch:
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(60 * time.Second):
		return nil, fmt.Errorf("timeout waiting for message from party %d", fromParty)
	}
}

// ReceiveAll implements mpc.Transport - receives one message from each party in order
func (ct *ClusterTransport) ReceiveAll(ctx context.Context, fromParties []int) ([][]byte, error) {
	results := make([][]byte, len(fromParties))
	for i, party := range fromParties {
		data, err := ct.Receive(ctx, party)
		if err != nil {
			return nil, err
		}
		results[i] = data
	}
	return results, nil
}

// Close cleans up all connections and streams
func (ct *ClusterTransport) Close() error {
	ct.cancel()
	ct.closeConns()
	return nil
}

func (ct *ClusterTransport) closeConns() {
	for _, stream := range ct.peerStreams {
		_ = stream.CloseSend()
	}
	for _, conn := range ct.peerConns {
		_ = conn.Close()
	}
}
