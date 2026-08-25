package store

import (
	"codecservice/internal/model"
)

func (s *MemoryStore) CreateConversion(x *model.Conversion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conversions[x.ID] = x
	return nil
}

func (s *MemoryStore) GetConversion(id string) (*model.Conversion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.conversions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListConversions() []*model.Conversion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Conversion, 0, len(s.conversions))
	for _, x := range s.conversions {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) DeleteConversion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.conversions[id]; !ok {
		return ErrNotFound
	}
	delete(s.conversions, id)
	return nil
}
