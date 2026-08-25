// Version 领域模型（版本记录）。
package model

import (
	"strings"
	"time"
)

type Version struct {
	ID        string    `json:"id"`
	CodecID   string    `json:"codec_id"`
	Version   string    `json:"version"`
	Changelog string    `json:"changelog"`
	CreatedAt time.Time `json:"created_at"`
}

func (x *Version) Validate() error {
	x.CodecID = strings.TrimSpace(x.CodecID)
	if x.CodecID == "" {
		return NewValidationError("codec_id", "编码器 ID 不能为空")
	}
	x.Version = strings.TrimSpace(x.Version)
	if x.Version == "" {
		return NewValidationError("version", "版本号不能为空")
	}
	x.Changelog = strings.TrimSpace(x.Changelog)
	return nil
}

type VersionFilter struct {
	CodecID string
}

func (f VersionFilter) Match(x *Version) bool {
	if f.CodecID != "" && x.CodecID != f.CodecID {
		return false
	}
	return true
}
