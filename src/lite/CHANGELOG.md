# Changelog

## [Unreleased]

### Changed

- 登录态改用 `react-quanttide-auth@0.1.0-alpha.1`（`AuthProvider` + `useAuth`）：App 外壳包 Provider，「我的」页登录/账号信息/退出/重试全部走同一份登录态，页面不再自己持有 token 或调 `/userinfo`
- 核心包升 `quanttide-auth@0.1.0-alpha.5`：token 存储键统一为 `quanttide-auth-jwt`
- `services/auth.ts` 只剩类型与常量转发（不再自建服务层）

## [0.1.2] - 2026-12-08

### Changed

- 升 `quanttide-auth@0.1.0-alpha.4`：登录凭证错误统一提示「账号或密码错误」，不再显示服务端英文 OAuth 原文

## [0.1.1] - 2026-12-08

### Added

- 「我的」页接入量潮账号：未登录显登录表单，已登录显昵称/用户名/邮箱与退出登录；登录接入 npm 包 `quanttide-auth`（`AuthClient` 单例，唤醒重试包内处理），与 qtcloud-auth lite 同一套约定；顶栏加「我的」入口

### Changed

- 升 `quanttide-auth@0.1.0-alpha.3`：唤醒提示改用包提供的 `RetryInfo.hint` 与 `WAKING_HINT`，本地文案删除
- 升 `quanttide-auth@0.1.0-alpha.2`：登录遇网关 502/503/504 时显示「第 n/N 次重试」进度；服务端 401 原因不再被吞成 `HTTP 401`

## [0.1.0] - 2026-11-27

### Added

- 正式上架：去掉「研发中」状态标记；首页改聚合列表打包单元
- 麦肯锡营销案例方案落地实做：六步方案（可达性、UA 反爬、栏目定位、列表解析、主题筛选、详情元数据），状态转研发中
- 首个内容切片：获取麦肯锡官网的营销案例（market-management 营销管理，待分解）
- 初始化 lite 骨架（照 qtclass lite 惯例）：React 19 + Vite 外壳与路由、冒烟测试、README/ROADMAP、deploy-lite 工作流（桶 `qtdata-lite`、域名 `lite.data.quanttide.com`）；首个内容切片待定
