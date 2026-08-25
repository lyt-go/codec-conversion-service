// TypeRegistry 领域模型（类型注册）。
package model

import (
	"strings"
	"time"
)

type TypeRegistry struct {
	ID        string    `json:"id"`
	CodecID   string    `json:"codec_id"`
	TypeName  string    `json:"type_name"`
	Format    string    `json:"format"`
	SchemaID  string    `json:"schema_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (x *TypeRegistry) Validate() error {
	x.CodecID = strings.TrimSpace(x.CodecID)
	if x.CodecID == "" {
		return NewValidationError("codec_id", "编码器 ID 不能为空")
	}
	x.TypeName = strings.TrimSpace(x.TypeName)
	if x.TypeName == "" {
		return NewValidationError("type_name", "类型名不能为空")
	}
	x.Format = strings.TrimSpace(x.Format)
	x.SchemaID = strings.TrimSpace(x.SchemaID)
	return nil
}

type TypeRegistryFilter struct {
	CodecID  string
	TypeName string
}

func (f TypeRegistryFilter) Match(x *TypeRegistry) bool {
	if f.CodecID != "" && x.CodecID != f.CodecID {
		return false
	}
	if f.TypeName != "" && x.TypeName != f.TypeName {
		return false
	}
	return true
}
