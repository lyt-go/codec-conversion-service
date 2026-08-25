// Batch 领域模型（批量转换任务）。
package model

import (
	"strings"
	"time"
)

const (
	BatchStatusPending   = "pending"
	BatchStatusRunning   = "running"
	BatchStatusDone      = "done"
	BatchStatusFailed    = "failed"
	BatchStatusCancelled = "cancelled"
)

type Batch struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	CodecID    string    `json:"codec_id"`
	TotalCount int       `json:"total_count"`
	DoneCount  int       `json:"done_count"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (x *Batch) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.CodecID = strings.TrimSpace(x.CodecID)
	if x.CodecID == "" {
		return NewValidationError("codec_id", "编码器 ID 不能为空")
	}
	if x.TotalCount < 0 {
		return NewValidationError("total_count", "总条数不能为负数")
	}
	if x.DoneCount < 0 {
		return NewValidationError("done_count", "已完成条数不能为负数")
	}
	if x.DoneCount > x.TotalCount {
		return NewValidationError("done_count", "已完成条数不能大于总条数")
	}
	if x.Status == "" {
		x.Status = BatchStatusPending
	}
	if !BatchValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func BatchValidStatus(s string) bool {
	switch s {
	case BatchStatusPending, BatchStatusRunning, BatchStatusDone, BatchStatusFailed, BatchStatusCancelled:
		return true
	default:
		return false
	}
}

// batchTransitions 描述允许的状态流转。cancelled 视为终态之一，
// 与 failed 一致允许从 cancelled 重新切回 running 以便重试。
var batchTransitions = map[string]map[string]bool{
	BatchStatusPending:   {BatchStatusRunning: true, BatchStatusFailed: true, BatchStatusCancelled: true},
	BatchStatusRunning:   {BatchStatusDone: true, BatchStatusFailed: true, BatchStatusCancelled: true},
	BatchStatusFailed:    {BatchStatusRunning: true},
	BatchStatusCancelled: {BatchStatusRunning: true},
}

func BatchCanTransition(from, to string) bool {
	if m, ok := batchTransitions[from]; ok {
		return m[to]
	}
	return false
}

type BatchFilter struct {
	CodecID string
	Status  string
	Keyword string
}

func (f BatchFilter) Match(x *Batch) bool {
	if f.CodecID != "" && x.CodecID != f.CodecID {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(x.Name), k) {
			return false
		}
	}
	return true
}
