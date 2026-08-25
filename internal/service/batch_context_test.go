package service

import (
	"context"
	"testing"
	"codecservice/internal/model"
)

func TestCanceledBatchStopsBeforeCompletion(t *testing.T) {
	s := newEvalService()
	c, err := s.CreateCodec(model.Codec{Name: "cancel-json", Algorithm: "json"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	b, err := s.CreateBatch(model.Batch{Name: "cancel-me", CodecID: c.ID, TotalCount: 3})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ProcessBatch(ctx, b.ID); err == nil { t.Fatal("expected cancellation") }
	got, err := s.GetBatch(b.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if got.Status == model.BatchStatusDone || got.DoneCount == got.TotalCount { t.Fatalf("canceled batch completed: %#v", got) }
}
