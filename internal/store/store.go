// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"codecservice/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateCodec(x *model.Codec) error
	GetCodec(id string) (*model.Codec, error)
	GetCodecByName(v string) (*model.Codec, error)
	ListCodecs() []*model.Codec
	UpdateCodec(x *model.Codec) error
	DeleteCodec(id string) error
	CreateTypeRegistry(x *model.TypeRegistry) error
	GetTypeRegistry(id string) (*model.TypeRegistry, error)
	ListTypeRegistries() []*model.TypeRegistry
	DeleteTypeRegistry(id string) error
	CreateSchema(x *model.Schema) error
	GetSchema(id string) (*model.Schema, error)
	GetSchemaByName(v string) (*model.Schema, error)
	ListSchemas() []*model.Schema
	UpdateSchema(x *model.Schema) error
	DeleteSchema(id string) error
	CreateConversion(x *model.Conversion) error
	GetConversion(id string) (*model.Conversion, error)
	ListConversions() []*model.Conversion
	DeleteConversion(id string) error
	CreateVersion(x *model.Version) error
	GetVersion(id string) (*model.Version, error)
	ListVersions() []*model.Version
	DeleteVersion(id string) error
	CreateBatch(x *model.Batch) error
	GetBatch(id string) (*model.Batch, error)
	GetBatchByName(v string) (*model.Batch, error)
	ListBatches() []*model.Batch
	UpdateBatch(x *model.Batch) error
	DeleteBatch(id string) error
}
