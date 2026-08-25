package store

import (
	"codecservice/internal/model"
)

func (s *MemoryStore) CreateSchema(x *model.Schema) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.schemas {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.schemas[x.ID] = x
	return nil
}

func (s *MemoryStore) GetSchema(id string) (*model.Schema, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.schemas[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetSchemaByName(v string) (*model.Schema, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.schemas {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListSchemas() []*model.Schema {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Schema, 0, len(s.schemas))
	for _, x := range s.schemas {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateSchema(x *model.Schema) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.schemas[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.schemas {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.schemas[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteSchema(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.schemas[id]; !ok {
		return ErrNotFound
	}
	delete(s.schemas, id)
	return nil
}
