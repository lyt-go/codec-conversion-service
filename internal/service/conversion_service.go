package service

import (
	"sort"
	"time"

	"codecservice/internal/model"
	"codecservice/pkg/idgen"
)

func (s *Service) CreateConversion(input model.Conversion) (*model.Conversion, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		return nil, model.NewValidationError("codec_id", "关联的编码器不存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	if err := s.store.CreateConversion(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetConversion(id string) (*model.Conversion, error) {
	return s.store.GetConversion(id)
}

func (s *Service) ListConversions(filter model.ConversionFilter, page, size int) ([]*model.Conversion, int, error) {
	all := s.store.ListConversions()
	matched := make([]*model.Conversion, 0, len(all))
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
		return []*model.Conversion{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteConversion(id string) error {
	return s.store.DeleteConversion(id)
}
