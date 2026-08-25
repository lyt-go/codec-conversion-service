package store

import (
	"codecservice/internal/model"
)

func (s *MemoryStore) CreateBatch(x *model.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.batches {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.batches[x.ID] = x
	return nil
}

func (s *MemoryStore) GetBatch(id string) (*model.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.batches[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetBatchByName(v string) (*model.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.batches {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListBatches() []*model.Batch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Batch, 0, len(s.batches))
	for _, x := range s.batches {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateBatch(x *model.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.batches[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.batches {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.batches[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteBatch(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.batches[id]; !ok {
		return ErrNotFound
	}
	delete(s.batches, id)
	return nil
}
