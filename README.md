# 编解码 / 序列化

纯 Go 标准库（`net/http`）实现的后端服务，零第三方依赖，标准分层（cmd/internal/pkg），开箱即跑。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT/ADDR/MAX_PAGE_SIZE 环境变量覆盖
```

## 业务实体

Codec（编码器）、TypeRegistry（类型注册）、Schema（模式/契约）、Conversion（转换记录）、Version（版本记录）、Batch（批量转换任务）

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`。

| 模块 | 接口 | 说明 |
|------|------|------|
| codecs | POST /api/codecs | 创建Codec |
| codecs | GET /api/codecs | 列表查询（分页+筛选） |
| codecs | GET /api/codecs/{id} | 详情 |
| codecs | PUT /api/codecs/{id} | 更新 |
| codecs | DELETE /api/codecs/{id} | 删除 |
| codecs | PATCH /api/codecs/{id}/status | 状态流转 |
| type-registries | POST /api/type-registries | 创建TypeRegistry |
| type-registries | GET /api/type-registries | 列表查询（分页+筛选） |
| type-registries | GET /api/type-registries/{id} | 详情 |
| type-registries | DELETE /api/type-registries/{id} | 删除 |
| schemas | POST /api/schemas | 创建Schema |
| schemas | GET /api/schemas | 列表查询（分页+筛选） |
| schemas | GET /api/schemas/{id} | 详情 |
| schemas | PUT /api/schemas/{id} | 更新 |
| schemas | DELETE /api/schemas/{id} | 删除 |
| schemas | PATCH /api/schemas/{id}/status | 状态流转 |
| conversions | POST /api/conversions | 创建Conversion |
| conversions | GET /api/conversions | 列表查询（分页+筛选） |
| conversions | GET /api/conversions/{id} | 详情 |
| conversions | DELETE /api/conversions/{id} | 删除 |
| versions | POST /api/versions | 创建Version |
| versions | GET /api/versions | 列表查询（分页+筛选） |
| versions | GET /api/versions/{id} | 详情 |
| versions | DELETE /api/versions/{id} | 删除 |
| batches | POST /api/batches | 创建Batch |
| batches | GET /api/batches | 列表查询（分页+筛选） |
| batches | GET /api/batches/{id} | 详情 |
| batches | PUT /api/batches/{id} | 更新 |
| batches | DELETE /api/batches/{id} | 删除 |
| batches | PATCH /api/batches/{id}/status | 状态流转 |
| stats | GET /api/stats/overview | 全局统计总览 |

## 说明

- 数据存储为内存实现，重启即清空。
- input_size/output_size 单位为字节；total_count/done_count 为条数。
