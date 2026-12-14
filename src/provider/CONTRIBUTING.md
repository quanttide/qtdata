# 贡献指南 · provider

## 数据纪律（先读这一节）

**数据不进代码。** provider 里不出现任何一条配方的具体内容——不写默认注册表、不用 `go:embed`、不在代码里常量兜底。

| 项 | 规矩 |
|----|------|
| 配方注册表 | 只存在持久层：`content/recipes`（开发 file 驱动、生产 OSS 桶）。键与集合名写在 `internal/content`，内容本身一行都不在仓里 |
| 读取 | 一律走 `store.Store`，按请求现读；读不到回 503 或报错，**不许拿空列表、空对象冒充「零条」** |
| 写入 | 只走 `PUT /content/recipes`（身份云 Bearer、`content.Validate` 先校验后写），没有第二条写路径 |
| 上线一条配方 | 把整份注册表 PUT 上去一次，**不发版、不重启**。发版只跟代码走 |
| 测试 | 一律编造的假数据（`demo-*`），形状照契约即可；不拿线上配方、真实客户、真实链接当夹具 |
| 文档示例 | 同样不带真实数据；要举形状就写 `demo-alpha` 这类 |

**为什么。** 2026-12-10 用户裁定：内容硬编码进二进制属于违反工程规范——改一条配方要发一版服务，配方与代码版本被绑死，而且同一份配方在仓里、在持久层各存一份会漂移。此前 `internal/content/data/recipes.json` + `go:embed` 的做法已废弃，不要再加回来。

**一条配方的形状**（唯一定义，方案与契约在同一份里，不再拆两处）：

```json
{
  "slug": "demo-alpha",
  "name": "示例配方",
  "belongsTo": "demo-group 示例分组",
  "status": "wip",
  "summary": "一句话说明这条配方交付什么。",
  "goal": "目标：交付什么、换个人能不能重跑出来。",
  "steps": ["步骤一：做什么，不合规的数据怎么处理"],
  "slots": { "source": "输入数据源", "compute": "计算环境", "output": "输出载体" },
  "deployment": { "source": "本单接入的来源", "compute": "本单接入的算力", "output": "本单接入的交付形态" },
  "acceptance": [
    { "id": "stable-id", "standard": "判定句", "check": "怎么判（可重跑）", "evidence": "判完留什么证" }
  ],
  "input": [{ "name": "字段名", "type": "string", "doc": "含义", "constraint": "必填/值域" }],
  "output": [{ "name": "字段名", "type": "string", "doc": "含义", "guarantee": "承诺" }]
}
```

`acceptance[].id` 是全链路稳定的键：验证方按它判、按它写回证据。改标准文字可以，改 id 等于换了一条标准。

## 常用命令

```bash
go vet ./... && go test ./...                  # 门禁
curl -s https://api.quanttide.com/qtdata/content/recipes   # 导出注册表，取底稿与核对用
curl -X PUT https://api.quanttide.com/qtdata/content/recipes \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  --data-binary @recipes.json                  # 整体替换，服务端先校验后写
```

写入的落点由部署环境的持久层配置决定：生产 `QTDATA_STORE_DRIVER=oss`、`QTDATA_STORE_PATH=<桶>`、`QTDATA_OSS_ENDPOINT`、`QTDATA_OSS_ACCESS_KEY_ID`、`QTDATA_OSS_ACCESS_KEY_SECRET`。

## 其余约定

- CHANGELOG 只写用户可见变更，不写部署链路、CI 触发方式、域名、桶名、网关。
- 发版走 tag（`provider/vX.Y.Z`），内容变更不发版。
- 新增标准前先问「有没有第二条配方用得上」，别为一条配方造抽象（见 `docs/deviation-2026-12-09-recipe-verify.md` 的教训）。
