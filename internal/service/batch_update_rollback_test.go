package service

import (
	"testing"
	"codecservice/internal/model"
)

func TestRejectedBatchUpdateLeavesPreviousSnapshot(t *testing.T) {
	s := newEvalService()
	c, err := s.CreateCodec(model.Codec{Name: "batch-json", Algorithm: "json"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	b, err := s.CreateBatch(model.Batch{Name: "nightly", CodecID: c.ID, TotalCount: 10, DoneCount: 2})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.UpdateBatch(b.ID, model.Batch{Name: "renamed", CodecID: c.ID, TotalCount: 10, DoneCount: 99}); err == nil { t.Fatal("expected invalid update") }
	got, err := s.GetBatch(b.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if got.Name != "nightly" || got.DoneCount != 2 { t.Fatalf("rejected update leaked into batch: %#v", got) }
}
