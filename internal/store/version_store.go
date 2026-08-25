package store

import (
	"codecservice/internal/model"
)

func (s *MemoryStore) CreateVersion(x *model.Version) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[x.ID] = x
	return nil
}

func (s *MemoryStore) GetVersion(id string) (*model.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.versions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListVersions() []*model.Version {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Version, 0, len(s.versions))
	for _, x := range s.versions {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) DeleteVersion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.versions[id]; !ok {
		return ErrNotFound
	}
	delete(s.versions, id)
	return nil
}
