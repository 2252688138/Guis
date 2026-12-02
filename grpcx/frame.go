// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	// MaxMessageSize 单条消息上限（默认 4 MiB），与 grpc-go 的默认值一致。
	MaxMessageSize = 4 << 20
	// frameHeaderSize gRPC 消息前缀长度：1 字节压缩标志 + 4 字节大端长度。
	frameHeaderSize = 5
)

var (
	// ErrMessageTooLarge 消息超过上限。
	ErrMessageTooLarge = errors.New("grpcx: 消息超过大小上限")
	// ErrCompressed 对端启用了消息压缩（本包不支持）。
	ErrCompressed = errors.New("grpcx: 不支持压缩的消息")
)

// encodeMessage 把一条消息包装成 gRPC 帧（不压缩）。
func encodeMessage(msg []byte) ([]byte, error) {
	if len(msg) > MaxMessageSize {
		return nil, ErrMessageTooLarge
	}
	frame := make([]byte, frameHeaderSize+len(msg))
	frame[0] = 0
	binary.BigEndian.PutUint32(frame[1:frameHeaderSize], uint32(len(msg)))
	copy(frame[frameHeaderSize:], msg)
	return frame, nil
}

// appendMessage 把一条消息帧追加到 dst（避免重复分配，流式发送用）。
func appendMessage(dst, msg []byte) ([]byte, error) {
	if len(msg) > MaxMessageSize {
		return nil, ErrMessageTooLarge
	}
	var hdr [frameHeaderSize]byte
	binary.BigEndian.PutUint32(hdr[1:], uint32(len(msg)))
	dst = append(dst, hdr[:]...)
	return append(dst, msg...), nil
}

// decodeMessage 从 r 读出一条消息（max<=0 时用 MaxMessageSize）。
// 对端关闭且没有任何数据时返回 io.EOF。
func decodeMessage(r io.Reader, max int) ([]byte, error) {
	if max <= 0 {
		max = MaxMessageSize
	}
	var hdr [frameHeaderSize]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	if hdr[0] != 0 {
		return nil, ErrCompressed
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	if int(n) > max {
		return nil, ErrMessageTooLarge
	}
	if n == 0 {
		return []byte{}, nil
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return buf, nil
}
