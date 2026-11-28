# ginskiff

Gin + GORM 的 API 框架。

## 环境

Go 1.26+、MySQL 或 PostgreSQL、Redis。

## 使用

```bash
go mod tidy
cp config_example.yaml config.yaml
```

改 `config.yaml` 里的 `path.root_path`、数据库和 Redis，然后：

```bash
go run .
go run . -migrate
go run . -seeder
```

默认端口 `9801`。`-seeder` 会询问填充名称，输入 `all` 执行全部。

`config.yaml` 不提交。配置项见 `config_example.yaml`。

## 目录

```text
app/            控制器、模型、中间件、路由
config/         配置加载
database/       迁移和填充
internal/db     数据库
internal/redis  Redis
internal/logger 日志
internal/trace  请求 ID
internal/httpx  返回结构和分页
```

## 示例

- `GET /api/examples/hello`
- `GET /api/examples/echo?name=skiff`
- `GET /api/examples/users?page=1&page_size=10`

```go
response.OK(c, user)

response.Abort(c, response.NewError(
    http.StatusBadRequest,
    response.CodeParamError,
    response.Text(response.CodeParamError),
).WithError(err))

db.With(c).Where("id = ?", id).First(&user)
```

分页默认 10 条，最多 100 条。

```json
{"code": 0, "message": "ok", "data": {}, "trace_id": ""}
```
