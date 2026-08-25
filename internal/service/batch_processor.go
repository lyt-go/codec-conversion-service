package service

import (
	"context"
	"time"

	"codecservice/internal/model"
)

// ProcessBatch 推进一个批次的处理。
//
// 处理在收到 ctx 取消信号时立即停止：不再继续累加 DoneCount，
// 状态置为 BatchStatusCancelled（而非 done），并返回 ctx.Err()。
// 这避免了「调用方已取消、批次却仍跑到 done」的错误。
func (s *Service) ProcessBatch(ctx context.Context, id string) error {
	b, err := s.store.GetBatch(id)
	if err != nil {
		return err
	}
	b.Status = model.BatchStatusRunning
	if err := s.store.UpdateBatch(b); err != nil {
		return err
	}
	for i := b.DoneCount; i < b.TotalCount; i++ {
		// 在每一步处理前检查取消信号；一旦取消立刻跳出循环，
		// 不再推进 DoneCount，也不把状态置为 done。
		select {
		case <-ctx.Done():
			b.Status = model.BatchStatusCancelled
			_ = s.store.UpdateBatch(b)
			return ctx.Err()
		default:
		}
		time.Sleep(time.Millisecond)
		b.DoneCount = i + 1
	}
	b.Status = model.BatchStatusDone
	return s.store.UpdateBatch(b)
}
