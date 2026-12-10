# Changelog

## [Unreleased]

### 运维

- 网关补认领三支路由（`/qtdata/api/v1/qtdata/recipe-claims` 及 `{id}`），透传 `Authorization`；此前这些路径走网关一律 404。台账与写结论两支已随 v0.1.3 一并下架删除（先 `AbolishApi` 再 `DeleteApi`，直接删会报 `DependencyViolationApi`）
- terraform 补 provider 身份配置：`QTDATA_API_BASE_URL=https://api.quanttide.com`（不再有机器令牌变量）

## [0.0.1] - 2026-05-14

### 新增
- **Provider**: FastAPI 服务端，支持 Project/Task CRUD，集成 `fastapi-quanttide-project`
- **Studio**: Flutter 数据服务看板客户端，支持需求探索→约定启动→执行监控→验收交付四列看板
- **E2E 测试**: 基于 xdotool + httpx 的端到端测试框架，覆盖 provider 启停、Flutter 窗口操作、截图/录屏
- **Service 测试**: provider 与 studio 对接场景测试
- 项目文档：PRD、BRD、架构设计、ROADMAP
