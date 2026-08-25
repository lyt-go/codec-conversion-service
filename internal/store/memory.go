package store

import (
	"sync"

	"codecservice/internal/model"
)

type MemoryStore struct {
	mu             sync.RWMutex
	codecs         map[string]*model.Codec
	typeRegistries map[string]*model.TypeRegistry
	schemas        map[string]*model.Schema
	conversions    map[string]*model.Conversion
	versions       map[string]*model.Version
	batches        map[string]*model.Batch
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		codecs:         make(map[string]*model.Codec),
		typeRegistries: make(map[string]*model.TypeRegistry),
		schemas:        make(map[string]*model.Schema),
		conversions:    make(map[string]*model.Conversion),
		versions:       make(map[string]*model.Version),
		batches:        make(map[string]*model.Batch),
	}
}

var _ Store = (*MemoryStore)(nil)
