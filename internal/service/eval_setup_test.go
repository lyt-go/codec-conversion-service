package service

import (
	"codecservice/internal/config"
	"codecservice/internal/store"
	"codecservice/pkg/logger"
)

func newEvalService() *Service { return New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100}) }
