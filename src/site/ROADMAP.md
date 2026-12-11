# ROADMAP

展示站与 Studio 工作台（Flutter，`../studio`）分工：Site 面向对外展示，Studio 面向产品客户端。部署形态对齐 qtclass-site（静态构建 + OSS 托管），入口域名 `data.quanttide.com`。

## v0.1.0

- [x] 工程初始化：React 19 + TypeScript + Vite，对齐 qtclass-site 技术栈
- [x] 首页：业务定位 + 服务对象 + 核心竞争力（文案源自档案库经营现状）
- [x] 部署链路：构建产物上传 OSS + CDN，对齐 deploy-site 模式（桶 `qtdata-site`，`site/*` tag 触发）

## v0.2.0

- [x] 首页改版：讲清「通过平台提供数据处理服务」与两条交付路径（有现成配方 / 无配方继续定制且更贵）
- [ ] 服务详情页：数据处理、数据咨询的服务说明与案例（来源：`data/brochure`、`data/profile`）
- [ ] 首页内容契约化：文案从本地 JSON 契约读取，对齐数据驱动的产品研发方法
