# Provider（qtdata-provider）

量潮数据 Go 服务端：服务骨架（config / store / 日志 / 优雅关闭）+ qtdata 领域 CRUD。

## 资源与路由

| 领域 | 路由 |
|:-----|:-----|
| 健康检查 | `GET /healthz` |
| 内容下发 | `GET /recipes/`（配方注册表 + `version`，按请求从持久层读出） |
| 内容维护 | `GET /recipes`（导出原文）、`PUT /recipes`（整体替换，身份云 Bearer） |
| 数据集 | `/datasets`（CRUD，自 `examples/dataset-api` 整合） |
| 项目 | `/projects`（CRUD，接续 Python 版 Project 能力） |
| 任务 | `/tasks`（CRUD，接续 Python 版 Task 能力） |

## 结构

model（Project / Task / QtDataDataset）+ api（三个资源复用同一套五动作 CRUD）+ content（内容读持久层，装配版本闸门）+ store（file 本地 JSON / oss 对象存储，内容与领域记录同一层）+ middleware（CORS）+ config / version / cmd（服务装配）。

## 文档

三处，都在 `docs/` 下：

- [使用指南](docs/user-guide/index.md)——怎么启动、怎么配置、真命令走一遍；
- [接口参考](docs/api-references/index.md)——路由、字段、状态码与错误码，一资源一篇；
- [开发指南](docs/dev-guide/index.md)——目录落位、请求怎么走、加一个资源、服务边界；[路线图](ROADMAP.md)在仓根。

## 启动

```bash
cd src/provider
go run ./cmd/server
```

默认监听 `:8000`，配置见[使用指南](docs/user-guide/index.md)·配置。

## 验证

```bash
go build ./... && go vet ./... && go test ./...
```

## 历史

- Python FastAPI 版见 CHANGELOG `provider/v0.0.1`（2026-05-14）；2026-09-24 全量重写为 Go
- 数据集域原自 qtadmin provider 拆出为 `examples/dataset-api` 参考实现，同日整合回本服务
