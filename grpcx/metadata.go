// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
)

// Metadata 一组键值对，对应 gRPC 的 metadata / HTTP 头。
// 键必须小写、只含 [a-z0-9-_.]，以 "-bin" 结尾的键其值按 base64 在线上传输。
type Metadata map[string][]string

// NewMetadata 用若干 k-v 对构造 Metadata（同键会累加）。
func NewMetadata(kv ...string) Metadata {
	md := Metadata{}
	for i := 0; i+1 < len(kv); i += 2 {
		md.Add(kv[i], kv[i+1])
	}
	return md
}

// Get 取首个值（不存在返回空串）。
func (md Metadata) Get(k string) string {
	if md == nil {
		return ""
	}
	vs := md[strings.ToLower(k)]
	if len(vs) == 0 {
		return ""
	}
	return vs[0]
}

// GetAll 取全部值。
func (md Metadata) GetAll(k string) []string {
	if md == nil {
		return nil
	}
	return append([]string(nil), md[strings.ToLower(k)]...)
}

// Set 覆盖键值。
func (md Metadata) Set(k, v string) { md[strings.ToLower(k)] = []string{v} }

// Add 追加键值。
func (md Metadata) Add(k, v string) {
	k = strings.ToLower(k)
	md[k] = append(md[k], v)
}

// Del 删除键。
func (md Metadata) Del(k string) { delete(md, strings.ToLower(k)) }

// Clone 深拷贝（nil 接收者返回空 Metadata）。
func (md Metadata) Clone() Metadata {
	out := make(Metadata, len(md))
	for k, vs := range md {
		out[k] = append([]string(nil), vs...)
	}
	return out
}

// reservedMetadata 不允许业务覆盖的 HTTP/gRPC 保留头。
var reservedMetadata = map[string]bool{
	"content-type":      true,
	"content-length":    true,
	"te":                true,
	"trailer":           true,
	"connection":        true,
	"host":              true,
	"transfer-encoding": true,
	"grpc-timeout":      true,
}

// validMetadataKey 校验键名是否可上线（小写字母、数字、'-'、'_'、'.'）。
func validMetadataKey(k string) error {
	if k == "" {
		return fmt.Errorf("grpcx: metadata 键不能为空")
	}
	if reservedMetadata[k] || strings.HasPrefix(k, "grpc-") {
		return fmt.Errorf("grpcx: metadata 键 %q 是保留名", k)
	}
	for i := 0; i < len(k); i++ {
		b := k[i]
		switch {
		case b >= 'a' && b <= 'z', b >= '0' && b <= '9', b == '-', b == '_', b == '.':
		default:
			return fmt.Errorf("grpcx: metadata 键 %q 含非法字符（须小写）", k)
		}
	}
	return nil
}

// isBinaryKey 判断是否为二进制键（-bin 后缀）。
func isBinaryKey(k string) bool { return strings.HasSuffix(k, "-bin") }

// encodeValue 把值转换成可上线的字符串（-bin 键做 base64）。
func encodeValue(k, v string) string {
	if isBinaryKey(k) {
		return base64.StdEncoding.EncodeToString([]byte(v))
	}
	return v
}

// decodeValue 还原 -bin 键的 base64 值（失败时返回原文）。
func decodeValue(k, v string) string {
	if !isBinaryKey(k) {
		return v
	}
	if raw, err := base64.StdEncoding.DecodeString(v); err == nil {
		return string(raw)
	}
	return v
}

// applyToHeader 把 metadata 写入请求头（跳过非法键与保留名）。
func (md Metadata) applyToHeader(h http.Header) {
	for k, vs := range md {
		if validMetadataKey(k) != nil {
			continue
		}
		for _, v := range vs {
			h.Add(k, encodeValue(k, v))
		}
	}
}

// metadataFromHeader 从请求/响应头提取业务 metadata，过滤掉 gRPC 内部头。
func metadataFromHeader(h http.Header) Metadata {
	md := Metadata{}
	for k, vs := range h {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "grpc-") || reservedMetadata[lk] || lk == "user-agent" || lk == "date" {
			continue
		}
		for _, v := range vs {
			md[lk] = append(md[lk], decodeValue(lk, v))
		}
	}
	return md
}

// writeToTrailer 把 metadata 作为 HTTP trailer 写出（键加 TrailerPrefix 前缀，
// 这样不需要事先声明 Trailer 名）。
func (md Metadata) writeToTrailer(h http.Header) {
	for k, vs := range md {
		if validMetadataKey(k) != nil {
			continue
		}
		for _, v := range vs {
			h.Add(http.TrailerPrefix+k, encodeValue(k, v))
		}
	}
}
