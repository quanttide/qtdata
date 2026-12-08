# Changelog

## [Unreleased]

## [provider/v0.1.1] - 2026-12-08

### Added

- `GET /content`：Lite 内容载荷一次下发（`{"version":1,"recipes":[…]}`）。数据在 `internal/content/data/recipes.json`，`go:embed` 原样下发，不经 store、无写端点；与 qtclass provider 同形，改内容 = 改 JSON 再发一版
- `internal/middleware`：CORS（回显 Origin、允许 Authorization、`OPTIONS` 204），供跨源的 Lite 直连
- `cmd/server`：路由组装提为 `buildRouter(st)`，内容路由与三个 CRUD 资源同处注册，CORS 包在最外层

### 部署

- `manifests/terraform`：FC 3.0 容器函数 `qtdata-prod`（端口 8000，环境变量 `QTDATA_ADDR` / `QTDATA_STORE_PATH` / `QTDATA_LOG_FORMAT`）+ FC 默认角色与 HTTP 触发器；state 存 `oss://quanttide-terraform-state/qtdata/terraform.tfstate`
- `src/provider/Dockerfile`：多阶段构建静态二进制，运行时非 root
- `.github/workflows/deploy-provider.yml`：tag `provider/*` 触发——质量门禁 → 构建推 ACR `quanttide/qtdata-provider` → terraform apply
- 容器内只有 `/tmp` 可写，filestore 落 `/tmp/qtdata-store`：实例重启即失，CRUD 不承诺持久，持久化待 S3 驱动

### 文档

- `docs/` 重排为 user-guide / dev-guide / api-references 三类：新增 [接口参考·内容](docs/api-references/content.md)（载荷字段、状态码、跨域、加一条配方的流程），原 `docs/usage.md` 与根部 `ROADMAP.md` 拆入两类目录；README 与接口参考总表同步
- `docs/dev-guide/index.md`：目录落位加 `content/` 与 `middleware/`，服务边界由「只做资源存取」改为「资源存取 + 内容只读下发」

## [provider/v0.1.0] - 2026-09-24

Go 重写：Python FastAPI → Go 全量迁移；`examples/dataset-api` 整合进 provider。

### Added

- 服务骨架：`cmd/server` 装配（config → store → 路由 → 日志 → 优雅关闭）
- 配置：`internal/config`，JSON 文件 + `QTDATA_*` 环境变量覆盖（兼容无前缀旧名）
- 存储：`internal/store` — Store 接口 + filestore（本地 JSON 持久化，S3 预留），替代内存 dict
- 数据集 CRUD：`/api/v1/qtdata/datasets`（自 `examples/dataset-api` 整合）
- 项目 CRUD：`/api/v1/qtdata/projects`（接续 Python 版 Project 能力）
- 任务 CRUD：`/api/v1/qtdata/tasks`（接续 Python 版 Task 能力）
- 统一错误响应 `{"error": {"code", "message"}}` 与 `log/slog` 日志

### Changed

- 路由统一挂载 `/api/v1/qtdata/*`（原 `/projects`、`/tasks` 无前缀）
- 创建返回 `201` 并由服务端分配 id；更新统一 `PUT`（原 `PATCH`）

### Removed

- Python 实现：`app/`、`test/`、`pyproject.toml`、`uv.lock`

### Tests

- store / api / config 单元测试，httptest 覆盖三资源 CRUD 与校验

## [provider/v0.0.1] - 2026-05-14

### 新增

- FastAPI 服务脚手架，基于 `fastapi-quanttide-project` 的 Project/Task CRUD 路由
- 服务端模块结构：`app/main.py` 入口 + 分层模块
- Provider-Studio 集成：API 客户端与数据看板状态同步
- Service 测试覆盖 provider 与 studio 对接场景
