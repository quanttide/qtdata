# Changelog
### 运维

- 网关补认领与验证结论五支路由（`/qtdata/api/v1/qtdata/recipe-claims` 及 `{id}`、`all`、`{id}/acceptance`），透传 `Authorization`；此前这些路径走网关一律 404
- terraform 补 provider 身份配置：`QTDATA_API_BASE_URL=https://api.quanttide.com` 与 `QTDATA_API_TOKEN`（变量 `api_token`，空则不鉴权，仅限内网）


## [Unreleased]

### 变更

- 验证职责归位：配方结论由**量潮数据云（qtcloud-data）**跑出来，qtdata provider 只负责存证与公布——人身份不能写验证结论（人身份写 `acceptance` 回 401），机器令牌才能写；`by` 字段语义改为 `verifier`，默认 `qtcloud-data`；每条结论必须带证据
- 认领人一律由身份云回填（`owner`/`username`），客户端传什么都不采纳；读自己的认领要登录，读全量台账要机器令牌
- 上线门槛算出来而不是写出来：`verified` = 契约里每条标准都由验证方判通过且带证据，接口随记录返回 `verified` 与 `progress`
- Lite 侧验收标准改为**只读**：显示「通过 / 不通过 · 验证方 · 时间 · 证据」，未认领时提示「认领后由量潮数据云验证」，不提供人工勾选；新增认领表单（填本单三个槽位）与「我的」名单
- 跑批脚本改为站在验证方位置：`VERIFY_TOKEN` 机器令牌写结论，不再自己造认领记录

### 新增

- Provider 配方认领与验收判定：`GET/POST /api/v1/qtdata/recipe-claims`、`GET .../{id}`、`PUT .../{id}/acceptance`；判定必须带证据（没留证回 400），`marks` 留当前结论、`history` 追加留痕不覆盖；认领只认内容里已上架的配方
- `scripts/run-recipe-market-management.mjs`：把麦肯锡配方真跑一遍，按五条验收标准判定并把证据写回 provider——第一轮 3/5（解析过窄、发布日期未落地），修好解析与 `post-date` 抽取后第二轮 5/5，两轮十条留痕都在
- 配方实测回流：`market-management` 的步骤按这一轮复跑改准——国际站与国际站都要探（2026-12-09 两边都 200，早前「国际站不可达」属环境差异）、正文链接的 `<a>` 形态与导航筛法、详情页 `post-date` 取发布日期、命中 24 取 7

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
