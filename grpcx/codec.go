// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx

import (
	"encoding/json"
	"fmt"
)

// Codec 消息序列化接口。名字会作为 content-type 的后缀（application/grpc+<name>）。
// 想接 protobuf 只需自己实现一个调用 proto.Marshal / proto.Unmarshal 的 Codec，
// 本包不强制任何序列化依赖。
type Codec interface {
	// Name 编码名（如 "json"、"proto"），用于协商 content-type。
	Name() string
	// Marshal 把 v 序列化成字节。
	Marshal(v any) ([]byte, error)
	// Unmarshal 把字节反序列化到 v。
	Unmarshal(data []byte, v any) error
}

// JSONCodec 基于 encoding/json 的默认编解码器，适合 JSON 友好的业务与联调。
type JSONCodec struct{}

// Name 实现 Codec。
func (JSONCodec) Name() string { return "json" }

// Marshal 实现 Codec。
func (JSONCodec) Marshal(v any) ([]byte, error) { return json.Marshal(v) }

// Unmarshal 实现 Codec。
func (JSONCodec) Unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }

// RawCodec 直接透传 []byte（v 必须是 []byte 或 *[]byte），适合已有 protobuf 生态
// 自己编解码、或调试时看原始字节。
type RawCodec struct{}

// Name 实现 Codec。
func (RawCodec) Name() string { return "proto" }

// Marshal 实现 Codec。
func (RawCodec) Marshal(v any) ([]byte, error) {
	switch m := v.(type) {
	case nil:
		return nil, nil
	case []byte:
		return m, nil
	case string:
		return []byte(m), nil
	case *[]byte:
		if m == nil {
			return nil, nil
		}
		return *m, nil
	}
	return nil, fmt.Errorf("grpcx: RawCodec 无法序列化 %T", v)
}

// Unmarshal 实现 Codec。
func (RawCodec) Unmarshal(data []byte, v any) error {
	switch out := v.(type) {
	case nil:
		return nil
	case *[]byte:
		*out = append([]byte(nil), data...)
		return nil
	case *string:
		*out = string(data)
		return nil
	}
	return fmt.Errorf("grpcx: RawCodec 无法反序列化到 %T", v)
}

// DefaultCodec 默认编解码器（JSON）。
var DefaultCodec Codec = JSONCodec{}
