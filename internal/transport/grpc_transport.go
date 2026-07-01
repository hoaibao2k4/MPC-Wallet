package transport

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/coinbase/cb-mpc-go/internal/mpcpb"
)

// MessageStream định nghĩa interface chung cho cả gRPC Client và Server Stream
// Interface này giúp chúng ta dùng chung logic cho cả Client và Server
type MessageStream interface {
	Send(*mpcpb.MPCMessage) error
	Recv() (*mpcpb.MPCMessage, error)
}

// GRPCTransport là bộ bọc (wrapper) giúp gRPC Stream hoạt động như mpc.Transport
type GRPCTransport struct {
	stream MessageStream // Luồng gRPC 2 chiều
	self   int           // ID của bên hiện tại (ví dụ: 0 là P1, 1 là P2)

	recvChans map[int]chan []byte
	mutex     sync.Mutex // Đảm bảo an toàn khi truy cập recvChans
	writeMu   sync.Mutex // Đảm bảo an toàn khi gọi Send() trên gRPC stream
	errChan   chan error // Kênh báo lỗi
	cancel    context.CancelFunc // Dùng để hủy luồng đọc nền
}

// NewGRPCTransport khởi tạo một GRPCTransport mới và bắt đầu luồng đọc nền (background reader)
func NewGRPCTransport(ctx context.Context, stream MessageStream, self int, parties int) *GRPCTransport {
	ctx, cancel := context.WithCancel(ctx)
	t := &GRPCTransport{
		stream:    stream,
		self:      self,
		recvChans: make(map[int]chan []byte),
		errChan:   make(chan error, 1),
		cancel:    cancel,
	}

	// Khởi tạo các channel cho mỗi party khác trong mạng lưới
	for i := 0; i < parties; i++ {
		if i != self {
			t.recvChans[i] = make(chan []byte, 100) // Buffer 100 tin nhắn
		}
	}

	// Khởi chạy một Goroutine để liên tục đọc tin nhắn từ gRPC stream
	go t.readLoop(ctx)

	return t
}

// readLoop liên tục lắng nghe tin nhắn từ stream gRPC và đẩy vào channel tương ứng
func (t *GRPCTransport) readLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			// Ngừng đọc khi context bị hủy
			return
		default:
			// Đọc tin nhắn từ luồng gRPC
			msg, err := t.stream.Recv()
			if err != nil {
				// Nếu có lỗi, đẩy vào errChan và kết thúc
				select {
				case t.errChan <- err:
				default:
				}
				return
			}

			// Khóa mutex và đẩy dữ liệu vào đúng kênh của sender
			t.mutex.Lock()
			ch, ok := t.recvChans[int(msg.Sender)]
			t.mutex.Unlock()

			if ok {
				ch <- msg.Data
			}
		}
	}
}

// Send triển khai interface mpc.Transport, gửi tin nhắn đến 1 receiver cụ thể
func (t *GRPCTransport) Send(ctx context.Context, receiver int, data []byte) error {
	// Khởi tạo gói tin Protobuf
	msg := &mpcpb.MPCMessage{
		Sender:   int32(t.self),
		Receiver: int32(receiver),
		Data:     data,
	}
	// Gửi thẳng vào gRPC stream
	t.writeMu.Lock()
	defer t.writeMu.Unlock()
	return t.stream.Send(msg)
}

// Receive triển khai interface mpc.Transport, lấy tin nhắn từ 1 sender cụ thể
func (t *GRPCTransport) Receive(ctx context.Context, sender int) ([]byte, error) {
	t.mutex.Lock()
	ch, ok := t.recvChans[sender]
	t.mutex.Unlock()

	if !ok {
		return nil, fmt.Errorf("không tìm thấy kênh dữ liệu cho sender %d", sender)
	}

	// Chờ dữ liệu trong channel với timeout 30s hoặc context bị hủy
	select {
	case data := <-ch:
		return data, nil // Nhận được dữ liệu thành công
	case err := <-t.errChan:
		return nil, fmt.Errorf("lỗi stream: %w", err) // Báo lỗi nếu luồng gRPC chết
	case <-ctx.Done():
		return nil, ctx.Err() // Báo lỗi nếu context hết hạn
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("timeout chờ tin nhắn từ %d", sender)
	}
}

// ReceiveAll triển khai interface mpc.Transport, nhận tin từ nhiều senders
func (t *GRPCTransport) ReceiveAll(ctx context.Context, senders []int) ([][]byte, error) {
	res := make([][]byte, len(senders))
	// Chạy vòng lặp gọi Receive() cho từng sender
	for i, sender := range senders {
		data, err := t.Receive(ctx, sender)
		if err != nil {
			return nil, err
		}
		res[i] = data
	}
	return res, nil
}

// Close dọn dẹp các tài nguyên
func (t *GRPCTransport) Close() error {
	t.cancel() // Hủy readLoop
	return nil
}
