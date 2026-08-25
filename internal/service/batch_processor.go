package service

import (
	"context"
	"time"

	"codecservice/internal/model"
)

// ProcessBatch advances a batch for the caller.
func (s *Service) ProcessBatch(ctx context.Context, id string) error {
	b, err := s.store.GetBatch(id)
	if err != nil { return err }
	b.Status = model.BatchStatusRunning
	if err := s.store.UpdateBatch(b); err != nil { return err }
	for i := b.DoneCount; i < b.TotalCount; i++ {
		time.Sleep(time.Millisecond)
		b.DoneCount = i + 1
	}
	b.Status = model.BatchStatusDone
	return s.store.UpdateBatch(b)
}
