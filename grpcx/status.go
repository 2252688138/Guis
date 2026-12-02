// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Code gRPC 状态码（与官方定义一一对应）。
type Code uint32

const (
	// OK 成功。
	OK Code = 0
	// Canceled 调用被取消。
	Canceled Code = 1
	// Unknown 未知错误。
	Unknown Code = 2
	// InvalidArgument 参数非法。
	InvalidArgument Code = 3
	// DeadlineExceeded 超时。
	DeadlineExceeded Code = 4
	// NotFound 资源不存在。
	NotFound Code = 5
	// AlreadyExists 资源已存在。
	AlreadyExists Code = 6
	// PermissionDenied 无权限。
	PermissionDenied Code = 7
	// ResourceExhausted 资源耗尽（限流、配额）。
	ResourceExhausted Code = 8
	// FailedPrecondition 前置条件不满足。
	FailedPrecondition Code = 9
	// Aborted 并发冲突导致中止。
	Aborted Code = 10
	// OutOfRange 越界。
	OutOfRange Code = 11
	// Unimplemented 方法未实现。
	Unimplemented Code = 12
	// Internal 内部错误。
	Internal Code = 13
	// Unavailable 服务不可用。
	Unavailable Code = 14
	// DataLoss 数据损坏。
	DataLoss Code = 15
	// Unauthenticated 未认证。
	Unauthenticated Code = 16
)

var codeNames = map[Code]string{
	OK:                 "OK",
	Canceled:           "Canceled",
	Unknown:            "Unknown",
	InvalidArgument:    "InvalidArgument",
	DeadlineExceeded:   "DeadlineExceeded",
	NotFound:           "NotFound",
	AlreadyExists:      "AlreadyExists",
	PermissionDenied:   "PermissionDenied",
	ResourceExhausted:  "ResourceExhausted",
	FailedPrecondition: "FailedPrecondition",
	Aborted:            "Aborted",
	OutOfRange:         "OutOfRange",
	Unimplemented:      "Unimplemented",
	Internal:           "Internal",
	Unavailable:        "Unavailable",
	DataLoss:           "DataLoss",
	Unauthenticated:    "Unauthenticated",
}

// String 返回状态码名称。
func (c Code) String() string {
	if s, ok := codeNames[c]; ok {
		return s
	}
	return "Code(" + strconv.FormatUint(uint64(c), 10) + ")"
}

// Status 是本包统一错误类型：一个 gRPC 状态码 + 描述信息。
type Status struct {
	// Code 状态码。
	Code Code
	// Message 描述信息（会放进 grpc-message trailer）。
	Message string
	// Err 底层错误（可选，仅本地使用，不会传输）。
	Err error
}

// Error 实现 error。
func (s *Status) Error() string {
	if s == nil {
		return "<nil>"
	}
	return "grpcx: code = " + s.Code.String() + " desc = " + s.Message
}

// Unwrap 支持 errors.Is / errors.As 穿透到底层错误。
func (s *Status) Unwrap() error {
	if s == nil {
		return nil
	}
	return s.Err
}

// New 构造一个状态错误。
func New(c Code, msg string) *Status { return &Status{Code: c, Message: msg} }

// Errorf 构造一个带格式化描述的状态错误。
func Errorf(c Code, format string, args ...any) *Status {
	return &Status{Code: c, Message: fmt.Sprintf(format, args...)}
}

// Wrap 用一个状态码包裹已有错误（保留 Cause 供 errors.Is 穿透）。
func Wrap(c Code, err error) *Status {
	if err == nil {
		return nil
	}
	return &Status{Code: c, Message: err.Error(), Err: err}
}

// FromError 把任意错误转换成 Status：nil → nil，*Status 原样返回，
// 其余归为 Unknown（消息取错误文本）。
func FromError(err error) *Status {
	if err == nil {
		return nil
	}
	var st *Status
	if errors.As(err, &st) {
		return st
	}
	return &Status{Code: Unknown, Message: err.Error(), Err: err}
}

// CodeOf 取错误的状态码（nil 返回 OK）。
func CodeOf(err error) Code {
	st := FromError(err)
	if st == nil {
		return OK
	}
	return st.Code
}

// Is 判断错误的状态码是否等于 c（等价于官方 status.Code(err) == c）。
func Is(err error, c Code) bool { return CodeOf(err) == c }

// ErrNoMessage 表示对端在返回 OK 的情况下没有给出消息（本包内部错误）。
var ErrNoMessage = errors.New("grpcx: 响应缺少消息帧")

// grpcTimeUnit 把时长单位映射到 gRPC 超时后缀。
// grpc-timeout 的取值形如 "1S"、"200m"、"1500u"，最多 8 位数字。
func encodeTimeout(nanos int64) string {
	const max = 100000000 // 8 位数字上限
	if nanos <= 0 {
		return "1n"
	}
	switch {
	case nanos/1e9 < max:
		if nanos%1e9 == 0 {
			return strconv.FormatInt(nanos/1e9, 10) + "S"
		}
	case nanos/1e6 < max:
		return strconv.FormatInt(nanos/1e6+1, 10) + "m"
	case nanos/1e3 < max:
		return strconv.FormatInt(nanos/1e3+1, 10) + "u"
	}
	return strconv.FormatInt(nanos+1, 10) + "n"
}

// decodeTimeout 解析 grpc-timeout，返回纳秒数。
func decodeTimeout(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 2 || len(s) > 9 {
		return 0, false
	}
	n, err := strconv.ParseInt(s[:len(s)-1], 10, 64)
	if err != nil || n < 0 {
		return 0, false
	}
	switch s[len(s)-1] {
	case 'H':
		return n * int64(3600e9), true
	case 'M':
		return n * int64(60e9), true
	case 'S':
		return n * int64(1e9), true
	case 'm':
		return n * int64(1e6), true
	case 'u':
		return n * int64(1e3), true
	case 'n':
		return n, true
	}
	return 0, false
}

// encodeGrpcMessage 按 gRPC 规范对 grpc-message 做百分号编码：
// 可打印 ASCII（0x20-0x7E，除 %）原样保留，其余字节编码成 %XX。
func encodeGrpcMessage(msg string) string {
	needed := false
	for i := 0; i < len(msg); i++ {
		if b := msg[i]; b < 0x20 || b > 0x7E || b == '%' {
			needed = true
			break
		}
	}
	if !needed {
		return msg
	}
	var sb strings.Builder
	sb.Grow(len(msg) * 3)
	for i := 0; i < len(msg); i++ {
		b := msg[i]
		if b < 0x20 || b > 0x7E || b == '%' {
			sb.WriteByte('%')
			sb.WriteByte(upperHex[b>>4])
			sb.WriteByte(upperHex[b&0x0f])
			continue
		}
		sb.WriteByte(b)
	}
	return sb.String()
}

const upperHex = "0123456789ABCDEF"

// decodeGrpcMessage 还原 grpc-message 的百分号编码（非法序列保持原样）。
func decodeGrpcMessage(msg string) string {
	if !strings.Contains(msg, "%") {
		return msg
	}
	var sb strings.Builder
	sb.Grow(len(msg))
	for i := 0; i < len(msg); i++ {
		if msg[i] != '%' || i+2 >= len(msg) {
			sb.WriteByte(msg[i])
			continue
		}
		hi, ok1 := hexVal(msg[i+1])
		lo, ok2 := hexVal(msg[i+2])
		if !ok1 || !ok2 {
			sb.WriteByte(msg[i])
			continue
		}
		sb.WriteByte(hi<<4 | lo)
		i += 2
	}
	return sb.String()
}

func hexVal(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}
