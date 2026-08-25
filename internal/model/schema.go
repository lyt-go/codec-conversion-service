// Schema 领域模型（模式/契约）。
package model

import (
	"strings"
	"time"
)

const (
	SchemaStatusDraft      = "draft"
	SchemaStatusPublished  = "published"
	SchemaStatusDeprecated = "deprecated"
)

type Schema struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Version     string    `json:"version"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (x *Schema) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Description = strings.TrimSpace(x.Description)
	x.Content = strings.TrimSpace(x.Content)
	if x.Content == "" {
		return NewValidationError("content", "模式内容不能为空")
	}
	x.Version = strings.TrimSpace(x.Version)
	if x.Status == "" {
		x.Status = SchemaStatusDraft
	}
	if !SchemaValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func SchemaValidStatus(s string) bool {
	switch s {
	case SchemaStatusDraft, SchemaStatusPublished, SchemaStatusDeprecated:
		return true
	default:
		return false
	}
}

var schemaTransitions = map[string]map[string]bool{
	SchemaStatusDraft:      {SchemaStatusPublished: true, SchemaStatusDeprecated: true},
	SchemaStatusPublished:  {SchemaStatusDeprecated: true},
	SchemaStatusDeprecated: {SchemaStatusDraft: true},
}

func SchemaCanTransition(from, to string) bool {
	if m, ok := schemaTransitions[from]; ok {
		return m[to]
	}
	return false
}

type SchemaFilter struct {
	Status  string
	Keyword string
}

func (f SchemaFilter) Match(x *Schema) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(x.Name), k) &&
			!strings.Contains(strings.ToLower(x.Description), k) {
			return false
		}
	}
	return true
}
