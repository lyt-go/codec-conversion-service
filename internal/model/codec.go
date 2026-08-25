// Codec 领域模型（编码器）。
package model

import (
	"strings"
	"time"
)

const (
	CodecStatusEnabled  = "enabled"
	CodecStatusDisabled = "disabled"

	CodecAlgoJSON     = "json"
	CodecAlgoProtobuf = "protobuf"
	CodecAlgoMsgpack  = "msgpack"
	CodecAlgoBase64   = "base64"
	CodecAlgoGzip     = "gzip"
)

type Codec struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Algorithm   string    `json:"algorithm"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (x *Codec) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Algorithm = strings.TrimSpace(x.Algorithm)
	if !CodecValidAlgorithm(x.Algorithm) {
		return NewValidationError("algorithm", "算法不合法")
	}
	x.Version = strings.TrimSpace(x.Version)
	x.Description = strings.TrimSpace(x.Description)
	if x.Status == "" {
		x.Status = CodecStatusEnabled
	}
	if !CodecValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func CodecValidAlgorithm(s string) bool {
	switch s {
	case CodecAlgoJSON, CodecAlgoProtobuf, CodecAlgoMsgpack, CodecAlgoBase64, CodecAlgoGzip:
		return true
	default:
		return false
	}
}

func CodecValidStatus(s string) bool {
	switch s {
	case CodecStatusEnabled, CodecStatusDisabled:
		return true
	default:
		return false
	}
}

var codecTransitions = map[string]map[string]bool{
	CodecStatusEnabled:  {CodecStatusDisabled: true},
	CodecStatusDisabled: {CodecStatusEnabled: true},
}

func CodecCanTransition(from, to string) bool {
	if m, ok := codecTransitions[from]; ok {
		return m[to]
	}
	return false
}

type CodecFilter struct {
	Algorithm string
	Status    string
	Keyword   string
}

func (f CodecFilter) Match(x *Codec) bool {
	if f.Algorithm != "" && x.Algorithm != f.Algorithm {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(x.Name), k) &&
			!strings.Contains(strings.ToLower(x.Description), k) {
			return false
		}
	}
	return true
}
