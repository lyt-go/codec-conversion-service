package service

import (
	"sort"
	"time"

	"codecservice/internal/model"
	"codecservice/pkg/idgen"
)

func (s *Service) CreateTypeRegistry(input model.TypeRegistry) (*model.TypeRegistry, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		return nil, model.NewValidationError("codec_id", "关联的编码器不存在")
	}
	if input.SchemaID != "" {
		if _, err := s.store.GetSchema(input.SchemaID); err != nil {
			return nil, model.NewValidationError("schema_id", "关联的模式不存在")
		}
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	if err := s.store.CreateTypeRegistry(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetTypeRegistry(id string) (*model.TypeRegistry, error) {
	return s.store.GetTypeRegistry(id)
}

func (s *Service) ListTypeRegistries(filter model.TypeRegistryFilter, page, size int) ([]*model.TypeRegistry, int, error) {
	all := s.store.ListTypeRegistries()
	matched := make([]*model.TypeRegistry, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.TypeRegistry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteTypeRegistry(id string) error {
	return s.store.DeleteTypeRegistry(id)
}
