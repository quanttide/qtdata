# 开发者指南

qtdata 是把数据项目固化为可复用配方的业务仓：provider 下发内容、记录认领，配方站与观测面只读。本页说明代码结构、一次请求的处理链路与数据存储方式。

## 仓库结构

```
src/provider/            – Go 服务端（qtdata-provider）
  cmd/server/            – 装配：config / store / 路由 / 优雅关闭
  cmd/qtdata-content/    – 内容导入导出（注册表写进持久层）
  internal/api/          – api（三资源 CRUD + 内容下发 + 认领）
  internal/content/      – 内容读持久层、装配 version 闸门
  internal/store/        – file / oss 两驱动
  internal/model/        – 数据集 / 项目 / 任务 / 认领
src/lite/                – React 19 + Vite 配方站（匿名可读）
src/studio/              – Flutter 观测面（配方目录、详情、认领单、我的）
src/site/                – 官网首页（未部署）
src/cli/                 – Rust CLI 骨架（四命令）
manifests/terraform/     – provider 的 FC 部署 IaC
tests/                   – 端到端测试
```

## 一次请求的处理链路

以 `GET /content` 为例：

1. `cmd/server` 装配：读配置（文件 + 环境变量）→ 建持久层（file 或 oss）→ 挂路由。
2. `middleware` 加 CORS 与日志。
3. `internal/api` 的 handler 调 `internal/content`。
4. `content.Load` 走 `store.Get("content", "recipes")` 取注册表原文；读不到直接报错，handler 回 503。
5. `content.Payload` 套上 `version` 返回。

认领（`POST /recipe-claims`）多两步：`middleware` 校验身份云 token，`api.NewRecipeCatalog(st)` 现读注册表、只认 `status` 为 `live` 的 slug（`wip` 在表里但未上架），再落库。

## 存储

`store.Store` 接口七个方法（`List` / `Get` / `Create` / `Update` / `Put` / `Delete` / `Close`），按集合名整取整存：

- `file`（开发、CI、单机）：集合名映射成文件路径，`qtdata/tasks` → `<QTDATA_STORE_PATH>/qtdata/tasks.json`，文件内是 `id → 原始 JSON`
- `oss`（生产 FC）：集合 `content` + id `recipes` → 对象 `content/recipes.json`，桶名走 `QTDATA_STORE_PATH`，端点与凭据走 `QTDATA_OSS_*`

`Put` 按指定 id 写入（不存在则建），内容数据用它，不靠随机 id。

## 内容纪律

数据不进代码：provider 里没有一条配方的具体内容，不用 `go:embed`，不在代码里常量兜底。完整规矩见 `src/provider/CONTRIBUTING.md`，三条要点：

- 内容只存在持久层（`content/recipes`），按请求现读；读不到回 503，不拿空列表冒充
- 写入只走 `cmd/qtdata-content`，服务没有写内容的端点
- 测试与文档示例一律 `demo-*` 假数据

## 前端两端

- lite：匿名可读，内容来自 `GET /content`，装载期给骨架、失败给重试、版本不兼容给原因；认领只读
- studio：登录后读配方目录、详情与认领单（`/recipe-claims/all` 看全量，`/recipe-claims` 看自己的），登录走身份云

两端都不存配方数据——内容改一次，两个站下次刷新就一致。

## 测试

```bash
cd src/provider && go vet ./... && go test ./...
cd src/lite && npx vitest run && npx tsc --noEmit && npx eslint src --max-warnings 0
cd src/studio && dart format --set-exit-if-changed . && flutter analyze && flutter test && python3 tool/check_font_chars.py
```
