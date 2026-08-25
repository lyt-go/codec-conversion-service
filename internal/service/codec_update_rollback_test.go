package service

import (
	"testing"
	"codecservice/internal/model"
)

func TestRejectedCodecRenameDoesNotLeak(t *testing.T) {
	s := newEvalService()
	first, err := s.CreateCodec(model.Codec{Name: "primary", Algorithm: "json"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.CreateCodec(model.Codec{Name: "backup", Algorithm: "gzip"}); err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.UpdateCodec(first.ID, model.Codec{Name: "backup", Algorithm: "json"}); err == nil { t.Fatal("expected duplicate name error") }
	got, err := s.GetCodec(first.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if got.Name != "primary" { t.Fatalf("rejected rename leaked: %q", got.Name) }
}
