# Changelog

## [Unreleased]

### 变更

- 内容端点路径改造：`GET /content` 改 `GET /recipes/`（注意结尾斜杠），原 `GET/PUT /content/recipes` 改 `GET/PUT /recipes`；studio 是消费端，取数路径同步为 `GET /recipes/`
- 认领功能整体移除：`/claims` 路由、认领单页面与读取客户端（`lib/claim/`、`test/claim/`）删除，导航由配方 / 认领单 / 我的 改为配方 / 我的，登录说明文案去掉认领口径

## [0.1.2] - 2026-12-10

### 维护

- 测试夹具改用编造的假数据（`demo-alpha`、示例企业），不再引用真实配方与客户名
- 夹具文案落在自带字体子集内，字体字符门禁恢复通过（此前新增文案含子集外字符被拦）
- 界面与功能无改动

## [0.1.1] - 2026-12-10

### 重写

- **推翻重写**：观测对象从项目看板换成配方链路（配方下发 → 认领成单 → 执行留证 → 验收判定）。删 5 Tab（总览/数据/项目/商务/资产）、四列看板与 `assets/data/seed_projects.json`——seed 退出运行时
- 新导航四项中的三项落地：**配方目录**（`GET /content`，与 lite 同一份，provider 改 JSON 发版即可见）、**配方详情**（目标 / 本单接入 / 步骤 / 验收标准四段，字段缺省整段不渲染）、**认领单**（默认全量，可切「我的」）、**我的**（登录与账号信息）
- 认领单数据源是 provider 新增的 `GET /recipe-claims/all`（未登录 401，登录即可读全量；暂不区分角色，身份云无角色字段）——旧的 `GET /recipe-claims` 仍只回自己的
- 登录走身份云 `/oauth/token` + `/userinfo`，失败口径与 lite 对齐：401「账号或密码错误」、502/503/504 唤醒提示、其余「登录失败，请稍后重试」，服务端英文原文不上界面
- token 存本地（Web 落 localStorage、桌面落应用配置），启动时恢复，页面不自持凭据

### 依赖

- 新增 `http`（网络）与 `shared_preferences`（登录态持久）；`assets/data/` 移除
- 服务地址构建期 `--dart-define` 注入（deploy-studio 传 `QTDATA_API_BASE_URL` / `QTCLOUD_AUTH_BASE_URL`，空值回退本机）

### 字体

- 按新文案重子集化四档字重（400/500/600/700）：源 google/fonts `NotoSansSC[wght].ttf` 实例化 → 按门禁字符表（316 字）子集 → 同步 name 表与 `usWeightClass`；每档约 118KB。新文案含登录/密码/槽位/昵称等旧界面没有的字，不重子集会显示为空

### 保留

- 工程家法未动：四条门禁（format / analyze / test / 字体字符）、`studio/*` tag 才部署、`go_router` 深链与 `Uri.base` 接管、分域结构与单文件 ≤250、自托管 canvaskit 与字体、`manifests/terraform`、三套测试边界
- 验收观测（F3）**未做**：判定归量潮数据云，读取方式未定——按 ROADMAP「拿不到就先不做，不造假数据」

## [0.1.0] - 2026-09-24

### 正式版口径
- **形态**：观测面展示件——数据为仓内 seed（真实案例：全球法规情报中心），商务数字为示例值（`pricingNote` 注明）；接通 Provider 属 ROADMAP 段四，完成后另发接通版
- **支持矩阵**：Web（产品形态）+ Linux 桌面（本地开发）；android / ios / macos / windows 脚手架在仓、不承诺支持
- **交付底座**：IaC v1（`manifests/terraform/`，OSS 三件套 import 后 `terraform plan` 零 diff）；CDN / DNS / 证书按家族惯例控制台配置、事实记录在其 README

### 变更（自 rc.6）
- SPA 深链兜底由临时对象复制换成 CDN 正统改写：`back_to_origin_url_rewrite`（`^/projects/.*` → `/index.html`，两个域名已配生效，参数记录在 manifests README）；workflow 删除对象复制步骤
- 三件套（STATUS / ROADMAP / TODO）按段三/四/五结果收口：段三选型、段四口径拍板、段五 IaC 与域名定案

### 发布工程（rc 期累计，明细见 rc.2–rc.6）
- 自带 CanvasKit 与 Noto Sans SC 字体子集，文字与引擎零国外 CDN 依赖；屏蔽 gstatic 验收脚本七项全绿
- 门禁四条进 CI（format / analyze / test / 字体字符），`main.dart.js`、字体、入口文件全部 no-cache
- `integration_test` 首例真跑 Linux 绿；测试三层边界成文

## [0.1.0-rc.6] - 2026-09-24

### 修复
- **深链冷启动落在列表页**（rc.5 验收截图抓出）：Web 构建里平台默认路由退化成 `/`，go_router 采用了 `initialLocation('/')` 而忽略浏览器真实地址——启动改用 `Uri.base` 显式取浏览器地址并 `overridePlatformDefaultLocation`，深链直达 Tab 确定性生效

## [0.1.0-rc.5] - 2026-09-24

### 修复
- **深链冷启动 404**：线上只有根路径改写，`/projects/:id?tab=` 直达、刷新、分享全返 OSS NoSuchKey（验收脚本实测抓出）——部署时按 seed 项目 id 把 `index.html` 复制为 `projects/<id>` 对象（no-cache + text/html），SPA 深链可用；CDN 路径改写函数名待查，方案与替换条件记在 ROADMAP 欠账
- 验收脚本忽略浏览器默认探测的 `/favicon.ico`（应用引的是 favicon.png，非资源缺失）

## [0.1.0-rc.4] - 2026-09-24

### 新增
- go_router 路由表（平台契约）：`/` 列表 + `/projects/:id?tab=<slug>` 深链直达详情 Tab，点 Tab 同步 URL；`main.dart` 改 `MaterialApp.router`；深链/未知 id/Tab 同步用例 5 个（总用例 26）
- `integration_test/` 首个端到端用例：启动 → 看板 → 详情 → 切资产 Tab，`-d linux` 真跑绿；三套测试边界写明（根 `tests/` / `test/` / `integration_test/`）
- 字体字符门禁 `tool/check_font_chars.py` 进 CI（quality-gates 第四条）：源码字符串与 seed 字符必须在自带字体子集内；字体四档按新字符表重新子集（667 源字符）
- 屏蔽 gstatic 的线上验收脚本 `scripts/check-web-gstatic-blocked.mjs`（标题/布局/文字/本地 canvaskit 等七项 + 截图）

### 变更
- 状态管理选型成文：0.1.0 继续 `setState`，偏离 Bloc 默认选型的理由写进 CONTRIBUTING；已许可依赖五行列明
- 支持矩阵写明：0.1.0 只承诺 Web + Linux，android/ios/macos/windows 不支持（六段验证后再入）
- `main.dart.js` 单独 no-cache——修一年长缓存让老用户跑旧代码的隐患（beta.3 修过 index 的同类问题）
- 详情页头部拆出 `detail_header.dart`（单文件 ≤250 约定）；三件套同步段三/四进度与已决事项

## [0.1.0-rc.3] - 2026-09-24

### 修复
- 正文全部文字不可见（白屏的第二段）：主题 `fontFamily: 'Inter'` 从未打包，中英文实际靠 fonts.gstatic.com 的 Roboto/NotoSansSC 顶着，gstatic 不通时布局渲染但一字不见——改为自带 Noto Sans SC 子集（400/500/600/700 四档 + 界面 6 个 emoji 字形，共 612KB），文字渲染零外部依赖；屏蔽 gstatic 复验：标题/卡片/徽章/数字/日期/💰 全部渲染

### 变更
- 部署 workflow：`assets/fonts/` 单独 no-cache，子集增字后不被一年长缓存挡住

## [0.1.0-rc.2] - 2026-09-24

### 修复
- 开屏白屏：`flutter build web` 默认 `--web-resources-cdn`，CanvasKit 从 `www.gstatic.com` 加载，国外 CDN 不通的机器一直白屏——CI 构建改用 `--no-web-resources-cdn`，改用仓内本地 `canvaskit/`（`useLocalCanvasKit: true`）
- web 加载期标题：`index.html` 静态 title 与 `apple-mobile-web-app-title` 由 `qtdata_studio` 改为「量潮数据」，不再等 Flutter 启动后才换名

## [0.1.0-rc.1] - 2026-09-24

### 新增
- 门禁进 CI：分支/PR 跑 format + analyze + test，`studio/*` tag 门禁通过后才构建部署（deploy-studio.yml 两作业形态）
- 界面数据换成真实案例——全球法规情报中心：16 个市场、八类监控维度、来源优先级与四条异常预案，矩阵 3 维 × 5 阶段 15 格、交付物 4 项、时间线 6 阶段 14 项（商务数字为示例值，pricingNote 注明）

### 重构
- lib 按域重排为 project / data / business / asset 四域 + 跨域 app，文件只属一域；widgets 正名为 views，撤掉按形状切的自造分组，test/ 与 lib/ 同名同构
- 越界文件拆分，最长文件降到 250 行以内
- README / ROADMAP / STATUS / TODO 按新域结构重写，新增开发约定 CONTRIBUTING

### 修复
- 「总览」Tab 命名跟着实际走，清掉仪表盘残留
- 补两处显式类型参数，消掉新静态检查规则命中的推断告警

### 变更
- 部署入口换到 studio.data.quanttide.com（CDN 新域名，HTTPS 实访 200）
- 静态检查加严：strict 三条语言开关 + 三条规则；Flutter 升到 3.44.9 与 CI 对齐

## [0.1.0-beta.4] - 2026-08-08

### 重构
- 详情页重构为 5 Tab（总览/数据/项目/商务/资产），每 Tab 独立 screen（lib/screens/tabs/）
- 信息归属修正：交付时间线归项目页（项目管理信息），商务管理阶段（调研→复盘）归商务页
- 矩阵重新定位为交付资产地图（资产页），单元格可点开资料弹窗
- 移动端适配：Responsive 断点（<640px 隐藏侧栏）、TabBar 可横滑、导出按钮图标化

### 新增
- 商务信息模型（BusinessInfo/Payment）与 seed 数据：报价（成本法/市场法/内部价）、合同、交付、结款
- 商务页四段：报价/合同/交付/结款 + 商务管理阶段步骤条
- 移动端视口测试（responsive_test），共 21 个测试

## [0.1.0-beta.3] - 2026-08-08

### 修复
- 部署 workflow：index.html / flutter_bootstrap.js 单独 no-cache，修复入口文件一年长缓存导致的老用户更新不生效

## [0.1.0-beta.2] - 2026-08-08

### 修复
- PWA manifest 品牌化：应用名改为「量潮数据」，主题色/启动色对齐品牌（#4F46E5 / #F1F5F9）
- 部署 workflow：manifest.json 单独 no-cache，避免一年长缓存导致 PWA 元信息更新不生效

## [0.1.0-beta.1] - 2026-08-08

### 重构
- 详情页组件分解：project_detail_screen（1031 行）拆分至 lib/widgets，页面精简至 ~150 行
- widgets 按粒度分组：common/（原子组件）、cards/（卡片）、dialogs/（弹窗）
- 首页与项目卡片去重：侧边栏、状态徽章、阶段标签改用共享组件
- ItemStatus 新增三态语义色扩展，统一矩阵/时间线配色（todo 浅灰、active 品牌靛蓝）
- 资料弹窗清理旧原型 mock（TMA 商标场景文件映射、Assignor 跑数摘要）

### 新增
- 永久组件测试 16 个（test/widgets + test/screens + helpers/seed），覆盖全部组件与页面

## [0.1.0-alpha.3] - 2026-08-08

### 重构
- mock 数据迁移为 JSON seed 数据（assets/data/seed_projects.json），删除 mock_data.dart
- 数据模型新增 fromJson 解析，Project 增加 id 标识
- 首页改为异步加载 seed 数据（加载中/失败提示）

### 新增
- 资产目录 assets/data/，注册于 pubspec.yaml

## [0.1.0-alpha.2] - 2026-08-08

### 重构
- 基于多页面原型（doc/index.html + doc/project.html）重写首页与项目详情页
- 数据模型对齐原型数据结构：交付物仪表、全流程二维矩阵、数据蓝图、交付时间线

### 新增
- 首页：统计卡片（可点击筛选）、筛选按钮组、项目卡片（状态徽章/阶段标签/交付物仪表/确认收入）
- 详情页：全流程进度总览（二维网格 + 图例）、完整数据蓝图、交付时间线、资料弹窗
- 侧边栏（量 logo + 导航图标）、深色 toast 提示

### 变更
- mock 数据替换为量潮科技数字化项目（议事决议数据需求点）
- 内部定价估算：议事决议数据需求点 0.8 万元（成本法×市场法×7折）
- mock 进度更新：单周示例上线完成，批量整理进行中

## [0.1.0-alpha.1] - 2026-07-29

### 重构
- 基于最新仪表盘原型（cloud4.html）重写首页
- 删除 qtdata-project 包及所有旧依赖（bloc/provider/quanttide_data）

### 新增
- 仪表盘首页：项目进度条可视化、过滤药丸、统计计数
- 项目详情页：进度条、交付目标、完整数据蓝图、交付时间线
- `Project` 数据模型，绑定真实项目数据（客户 受让人标准化）

### 依赖变更
- 移除 `flutter_bloc`、`provider`、`quanttide_data`、`qtdata_project`
- 仅保留 Flutter SDK + `cupertino_icons`

## [0.0.4] - 2026-05-14

### 变更
- mock 数据分离为独立模块，按 DRD 更新为工厂产量场景
- PipelinePanel 和 DatasetPanel 标题风格统一（流程 / 数据集）
- PipelinePanel 移除动态 title/description，使用硬编码标题
- 修复 HomePage 缺少 key 参数的 lint 警告

## [0.0.3] - 2026-05-14

### 新增
- DatasetPanel 数据集面板
- 基于 quanttide_data 0.3.0 的 DataScreen
- BoardBloc（替代 Provider 状态管理）
- 虚线占位组件（空列提示）

### 变更
- 升级依赖 quanttide_data 0.3.0，PipelineBloc 改用 Repository 模式
- DataBoard / DataBoardState → ProjectBoard / ProjectBoardState
- 主页切换为 NavigationRail 布局（看板 + 数据 双页）

## [0.0.2] - 2026-05-14

### 新增
- 集成 provider API，从服务端动态加载数据看板
- 加载状态与错误处理：loading spinner、失败提示与重试按钮
- 基于 `flutter_quanttide_project` 的 `ProjectBoardState` 状态管理

### 变更
- 首页从硬编码演示数据改为 Provider 数据驱动
- 依赖 `provider` 状态管理库

## [0.0.1] - 2026-05-12

### 新增
- 数据服务看板原型：需求探索 → 约定启动 → 执行监控 → 验收交付 四列看板
- 基于 `flutter_quanttide_project` 的 BoardView 布局
- `qtdata-project` 包：ProjectBoard 模型 + StageColumn 通用列组件
- Flutter Linux 构建与运行脚本 `scripts/run-studio-linux.sh`
