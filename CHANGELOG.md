# Changelog

## [Unreleased]

### 变更

- 配方升格为标准化单元的契约：`recipes.json` 的 `market-management` 补上 `goal`、`slots`、`deployment` 与 `acceptance`（五条，每条带「怎么判」与「留什么证据」）；槽位固定三个、产品只写在本单接入里，换客户只改那一段
- Lite 配方详情按「目标 / 本单接入 / 步骤 / 验收标准」四段渲染（字段缺省时按老形状降级），`models/recipe.ts` 同步补类型；provider 内容契约文档补字段说明

### 新增
- **Provider 上线**：`GET /content` 内容下发（仓内自持 `go:embed` + `version` 闸门）与 CORS；FC 3.0 容器函数 `qtdata-prod`、ACR 镜像、`deploy-provider` 流水线（tag `provider/*`）齐备，`manifests/terraform` 纳管

### 变更
- **Lite**: 初始化 src/lite 骨架（照 qtclass lite 惯例）——React 19 + Vite 外壳与路由、冒烟测试、README/ROADMAP、deploy-lite 工作流（桶 `qtdata-lite`、域名 `lite.data.quanttide.com`）；首个内容切片待定
- **Provider**: Python FastAPI → Go 全量重写（模块 `qtdata-provider`）：数据集/项目/任务 CRUD 统一挂 `/api/v1/qtdata/*`，filestore 本地 JSON 持久化，`cmd/server` 服务装配（config / slog / 优雅关闭）；`examples/dataset-api` 整合进 provider，`examples/` 目录移除

## [0.0.1] - 2026-05-14

### 新增
- **Provider**: FastAPI 服务端，支持 Project/Task CRUD，集成 `fastapi-quanttide-project`
- **Studio**: Flutter 数据服务看板客户端，支持需求探索→约定启动→执行监控→验收交付四列看板
- **E2E 测试**: 基于 xdotool + httpx 的端到端测试框架，覆盖 provider 启停、Flutter 窗口操作、截图/录屏
- **Service 测试**: provider 与 studio 对接场景测试
- 项目文档：PRD、BRD、架构设计、ROADMAP
