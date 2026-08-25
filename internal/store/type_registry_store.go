package store

import (
	"codecservice/internal/model"
)

func (s *MemoryStore) CreateTypeRegistry(x *model.TypeRegistry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.typeRegistries[x.ID] = x
	return nil
}

func (s *MemoryStore) GetTypeRegistry(id string) (*model.TypeRegistry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.typeRegistries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListTypeRegistries() []*model.TypeRegistry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TypeRegistry, 0, len(s.typeRegistries))
	for _, x := range s.typeRegistries {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) DeleteTypeRegistry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.typeRegistries[id]; !ok {
		return ErrNotFound
	}
	delete(s.typeRegistries, id)
	return nil
}
