package service

import (
	"testing"
	"codecservice/internal/model"
)

func TestRejectedSchemaRenameDoesNotLeak(t *testing.T) {
	s := newEvalService()
	first, err := s.CreateSchema(model.Schema{Name: "input", Content: "{}"})
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.CreateSchema(model.Schema{Name: "output", Content: "[]"}); err != nil { t.Fatalf("unexpected error: %v", err) }
	if _, err = s.UpdateSchema(first.ID, model.Schema{Name: "output", Content: "{}"}); err == nil { t.Fatal("expected duplicate name error") }
	got, err := s.GetSchema(first.ID)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if got.Name != "input" { t.Fatalf("rejected schema rename leaked: %q", got.Name) }
}
