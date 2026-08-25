package service

import (
	"sort"
	"time"

	"codecservice/internal/model"
	"codecservice/pkg/idgen"
)

func (s *Service) CreateBatch(input model.Batch) (*model.Batch, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetBatchByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		return nil, model.NewValidationError("codec_id", "关联的编码器不存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateBatch(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetBatch(id string) (*model.Batch, error) {
	return s.store.GetBatch(id)
}

func (s *Service) ListBatches(filter model.BatchFilter, page, size int) ([]*model.Batch, int, error) {
	all := s.store.ListBatches()
	matched := make([]*model.Batch, 0, len(all))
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
		return []*model.Batch{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateBatch(id string, input model.Batch) (*model.Batch, error) {
	exist, err := s.store.GetBatch(id)
	if err != nil {
		return nil, err
	}
	// 在副本上应用变更，名称冲突时 store.UpdateBatch 才会返回错误，
	// 此时原记录不会被改动，避免冲突更新污染已存储的记录。
	updated := *exist
	updated.Name = input.Name
	updated.CodecID = input.CodecID
	updated.TotalCount = input.TotalCount
	updated.DoneCount = input.DoneCount
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		return nil, model.NewValidationError("codec_id", "关联的编码器不存在")
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateBatch(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeleteBatch(id string) error {
	return s.store.DeleteBatch(id)
}

func (s *Service) TransitionBatch(id, target string) (*model.Batch, error) {
	if !model.BatchValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetBatch(id)
	if err != nil {
		return nil, err
	}
	if !model.BatchCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateBatch(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
