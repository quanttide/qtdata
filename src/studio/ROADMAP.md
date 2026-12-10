# Studio ROADMAP

> 2026-12-10 推翻重写。旧版规划的业务假设（项目外包看板 + seed JSON）作废，见文末「旧版留下的有效资产」。

## 为什么重写

旧 studio 是**能看不能连的展示件**：5 Tab（总览/数据/项目/商务/资产）配四列看板（需求探索→约定启动→执行监控→验收交付），数据是仓内手写的 seed JSON，段四「接通」拍板为展示件形态后就停在 2026-09-24 的 `studio/v0.1.0`。

同一时期 lite 跑通了真实业务，业务重心已经换位：

- **配方**是标准化单元——目标（goal）、三个槽位（slots）、本单接入（deployment）、验收标准（acceptance，每条带「怎么判」与「留什么证据」）
- **认领**是企业侧动作——登录后把三个槽位填成本单实际接入的产品（企业名 + 源 + 算力 + 产出）
- **验收**按标准留证据、由量潮数据云判定，qtdata 侧只读结论不判定

所以观测对象从「项目看板」换成**配方链路**：配方下发 → 认领成单 → 执行留证 → 验收判定。

## 定位

不变：观测面——「平台的正确视角是观测整个系统，而不是思考流程」（PMD）。

观测单位仍是**项目**：一次认领就是一单，一单即一个项目。这与 PMD「项目是平台的基本容器」一致。

与 lite 的分工：**lite 是对外消费面**（企业侧，只看自己那单，轻）；**studio 是观测面**（看全量，重，另出 Linux 桌面）。两边共用同一份配方内容与同一个账号体系，studio 不重复做 lite 已有的消费功能。

## 决定功能边界的三条数据事实

1. `GET /content` —— 配方内容公开下发，lite 与 studio 共用一份，改内容 = 改 `recipes.json` 再发一版 provider
2. 认领读接口只有 `GET /recipe-claims`（**listMine**，按身份过滤，越权读返回 403「只能看自己认领的记录」）；全量台账 `GET .../all` 已在 `provider/v0.1.3` 删除
3. 验收判定不在本仓——验证结论归量潮数据云，provider 不存 `marks` / `history` / `verified` / `progress`

**第 2、3 条是重写的前置依赖**：观测面要看全量、要看验收，这两样现在的数据源都给不了。

> **2026-12-10 进展**：依赖 A 已解——provider 加了 `GET /recipe-claims/all`（未登录 401，登录即可读全量，暂不区分角色）；依赖 B 未定，验收观测按计划不做。

## 主要功能

### F1 配方观测（数据现成，可直接做）

- **配方目录**：已上架配方列表——名称、归属（belongsTo）、摘要、状态（`status: wip/live`）
- **配方详情四段**：目标 / 本单接入 / 步骤 / 验收标准（每条显示「怎么判」与「留什么证据」）
- 数据源：`GET /content`，与 lite 同一份
- 怎么算完：provider 改 `recipes.json` 发一版，studio 不重部署即可见新配方

### F2 认领观测（缺数据源，依赖 A）

- **认领单列表（全量）**：配方、企业名、三个槽位的实际值、认领人、认领时间
- **认领单详情**：四个字段 + 该配方的验收标准对照
- 数据源现状：拿不到——provider 只按身份返回「我认领的」
- **依赖 A**：provider 加全量读接口（管理面），并明确谁能读

### F3 验收观测（缺数据源，依赖 B）

- 每条验收标准一行：判定（通过 / 不通过 / 未判）、验证方、时间、证据
- 数据源现状：拿不到——判定在量潮数据云，provider 不存
- **依赖 B**：与量潮数据云对齐读取方式（它的验证任务有没有可读接口，或由 provider 转发）
- **拿不到就先不做**，不造假数据——这是旧 studio 栽过的坑

### F4 账号与视角

- 登录走 `quanttide-auth`，与 lite 同一套（登录态、唤醒重试、401 中文口径都由包提供）
- 两种视角：看全量（内部观测）与看自己的（企业自看，等价 lite）
- 依赖 A 的接口必须带身份判定，否则越权读会重演

### 不做的

- **三资源 CRUD（datasets / projects / tasks）**：provider 仍提供，但 lite 不用、配方链路也不用，是旧形态残留。studio 不接；provider 侧是否下架另议
- **seed JSON 与四列看板**：数据换真，形态作废，`assets/data/seed_projects.json` 退出运行时
- **商务 Tab（报价/合同/结款）**：配方业务里没有对应数据源。用户故事地图的前四个阶段（需求探索、约定启动、执行监控、变更管理）当前无数据可观测，等合同类数据进 provider 再议

## 分段

| 段 | 一句话 | 怎么算完 | 状态 |
|---|---|---|---|
| **一段 · 数据源** | 先把依赖 A、B 谈下来——全量认领读接口 + 验收结论读法 | provider 有全量读接口且带身份判定；验收数据源有结论（做或不做都算完） | **A 已过**（2026-12-10）；B 待定 |
| **二段 · 配方与认领** | F1 + F2 落地，导航换成配方目录 / 认领单 / 我的 | 界面数据全来自 provider，seed JSON 删除 | **已过**（2026-12-10，`studio/v0.1.1`） |
| **三段 · 验收** | F3 落地（依赖 B 有结论才开） | 认领单详情里每条标准显示判定、验证方、时间、证据 | 未开——B 未定 |
| **四段 · 收口** | 删旧 5 Tab 与看板、四平台构建验证、发重写版 | `flutter build web` 与 Linux 构建通过；新旧功能在 CHANGELOG 交代清楚 | **删旧与发版已过**（v0.1.1）；四平台构建验证未做 |

## 每段跑什么

```bash
cd src/studio
dart format --set-exit-if-changed .   # 全程
flutter analyze                        # 全程
flutter test                           # 全程
python3 tool/check_font_chars.py       # 文案改了就跑：新字符必须在自带字体子集内
flutter build web                      # 二段起
```

二段起要能起 provider 联调：

```bash
cd src/provider && go run ./cmd/server
```

## 旧版留下的有效资产（不重写）

重写换的是业务形态，工程家法照旧：

- **门禁**：format + analyze + test + 字体字符四条进 CI，`studio/*` tag 才部署，分支与 PR 只跑门禁
- **结构**：`lib/` 按域分（`app/` + 各域 `models/ views/ screens/`），单文件 ≤250 行，约束写在 `CONTRIBUTING.md`
- **路由**：`go_router` + `MaterialApp.router`，深链 `/projects/:id?tab=<slug>` 用 `Uri.base` 接管，CDN `back_to_origin_url_rewrite` 正统改写
- **构建**：`--no-web-resources-cdn` 自托管 canvaskit 与 Noto Sans SC 字体子集，零国外 CDN 依赖；入口文件与字体 no-cache
- **交付**：`manifests/terraform/` plan 零 diff；入口 `studio.data.quanttide.com`
- **测试边界**：根 `tests/`（E2E）/ `test/`（单元）/ `integration_test/`（Linux 真跑）三套，首用例绿

## 欠账与待决

- **依赖 A、B 是重写的第一道闸**：谈不下来，F2/F3 就是空的——一段没过不进二段
- **`data.quanttide.com` 过渡态**：与 site 桶共存，site 上线时改指（2026-09-24 定案，执行挂 site 部署线）
- **四平台目录**（android/ios/macos/windows）建仓起未构建验证，支持矩阵只承诺 Web + Linux
- **平台契约只写了 `{产品}.cloud.quanttide.com`**，未写 studio 子域惯例（家族已在用 `studio.class`、`studio.health`），待补
- **旧版「模型从哪来」待决仍有效**：各域 `models/` 自留一份（6 个文件），接真数据时必须收敛到 provider 的 JSON 契约，不留第二份

## 待办

- [ ] 认领填报入口：现在只开 `POST /recipe-claims`，studio 只读认领单；填报界面归属待定（lite 侧已撤掉表单）
