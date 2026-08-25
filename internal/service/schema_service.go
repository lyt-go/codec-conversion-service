package service

import (
	"sort"
	"time"

	"codecservice/internal/model"
	"codecservice/pkg/idgen"
)

func (s *Service) CreateSchema(input model.Schema) (*model.Schema, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSchemaByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateSchema(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetSchema(id string) (*model.Schema, error) {
	return s.store.GetSchema(id)
}

func (s *Service) ListSchemas(filter model.SchemaFilter, page, size int) ([]*model.Schema, int, error) {
	all := s.store.ListSchemas()
	matched := make([]*model.Schema, 0, len(all))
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
		return []*model.Schema{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateSchema(id string, input model.Schema) (*model.Schema, error) {
	exist, err := s.store.GetSchema(id)
	if err != nil {
		return nil, err
	}
	// 在副本上应用变更，名称冲突时 store.UpdateSchema 才会返回错误，
	// 此时原记录不会被改动，避免冲突更新污染已存储的记录。
	updated := *exist
	updated.Name = input.Name
	updated.Description = input.Description
	updated.Content = input.Content
	updated.Version = input.Version
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateSchema(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeleteSchema(id string) error {
	return s.store.DeleteSchema(id)
}

func (s *Service) TransitionSchema(id, target string) (*model.Schema, error) {
	if !model.SchemaValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetSchema(id)
	if err != nil {
		return nil, err
	}
	if !model.SchemaCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateSchema(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
