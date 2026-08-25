package service

// Overview 返回全局统计总览：每个实体的总数与按状态分布。
func (s *Service) Overview() map[string]interface{} {
	return map[string]interface{}{
		"codecs":          s.countCodec(),
		"type-registries": s.countTypeRegistry(),
		"schemas":         s.countSchema(),
		"conversions":     s.countConversion(),
		"versions":        s.countVersion(),
		"batches":         s.countBatch(),
	}
}

func (s *Service) countCodec() map[string]interface{} {
	items := s.store.ListCodecs()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}

func (s *Service) countTypeRegistry() map[string]interface{} {
	items := s.store.ListTypeRegistries()
	return map[string]interface{}{"total": len(items)}
}

func (s *Service) countSchema() map[string]interface{} {
	items := s.store.ListSchemas()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}

func (s *Service) countConversion() map[string]interface{} {
	items := s.store.ListConversions()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}

func (s *Service) countVersion() map[string]interface{} {
	items := s.store.ListVersions()
	return map[string]interface{}{"total": len(items)}
}

func (s *Service) countBatch() map[string]interface{} {
	items := s.store.ListBatches()
	m := map[string]int{}
	for _, it := range items {
		m[it.Status]++
	}
	return map[string]interface{}{"total": len(items), "by_status": m}
}
