// Conversion 领域模型（转换记录）。
package model

import (
	"strings"
	"time"
)

const (
	ConversionStatusSuccess = "success"
	ConversionStatusFailed  = "failed"
)

type Conversion struct {
	ID         string    `json:"id"`
	CodecID    string    `json:"codec_id"`
	SourceType string    `json:"source_type"`
	TargetType string    `json:"target_type"`
	InputSize  int       `json:"input_size"`
	OutputSize int       `json:"output_size"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func (x *Conversion) Validate() error {
	x.CodecID = strings.TrimSpace(x.CodecID)
	if x.CodecID == "" {
		return NewValidationError("codec_id", "编码器 ID 不能为空")
	}
	x.SourceType = strings.TrimSpace(x.SourceType)
	if x.SourceType == "" {
		return NewValidationError("source_type", "源类型不能为空")
	}
	x.TargetType = strings.TrimSpace(x.TargetType)
	if x.TargetType == "" {
		return NewValidationError("target_type", "目标类型不能为空")
	}
	if x.InputSize < 0 {
		return NewValidationError("input_size", "输入大小不能为负数")
	}
	if x.OutputSize < 0 {
		return NewValidationError("output_size", "输出大小不能为负数")
	}
	if x.Status == "" {
		x.Status = ConversionStatusSuccess
	}
	if !ConversionValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func ConversionValidStatus(s string) bool {
	switch s {
	case ConversionStatusSuccess, ConversionStatusFailed:
		return true
	default:
		return false
	}
}

type ConversionFilter struct {
	CodecID string
	Status  string
}

func (f ConversionFilter) Match(x *Conversion) bool {
	if f.CodecID != "" && x.CodecID != f.CodecID {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
