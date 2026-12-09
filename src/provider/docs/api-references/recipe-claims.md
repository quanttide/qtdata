# 配方认领

路由前缀 `/api/v1/qtdata/recipe-claims`，落盘 `data/qtdata/recipe-claims.json`（集合名 `qtdata/recipe-claims`）。

**只记认领**。配方与验收标准在契约里（`GET /content`），验证结论与证据在量潮数据云那边——这里不存第二份，也就不需要为「谁能写结论」另造一套凭据。

## 认领对象

```json
{
  "id": "52963340dbc8b90a1ff3eaaafb0c6a31",
  "recipe": "market-management",
  "org": "试点企业",
  "source": "/insights 列表页",
  "compute": "本机 Node 22",
  "output": "结构化 JSON 元数据",
  "owner": "b798b603-ee99-49bf-86dd-3e2147afc7c4",
  "username": "数据负责人",
  "created_at": "2026-12-09T10:59:53Z"
}
```

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:-----|:-----|
| `recipe` | string | 是 | 配方 slug，必须在 `GET /content` 的 `recipes[].slug` 里，未上架回 `400` |
| `org` | string | 是 | 认领企业/项目名 |
| `source` / `compute` / `output` | string | 是 | 本单接入的三个槽位取值，缺一回 `400` |
| `owner` / `username` | string | 服务端写入 | 认领人，身份云 `/userinfo` 回填，客户端传什么都不采纳 |
| `created_at` | string | 服务端写入 | RFC3339 |

## 接口

| 方法 | 路径 | 凭据 | 说明 |
|:-----|:-----|:-----|:-----|
| POST | `/api/v1/qtdata/recipe-claims` | 身份云 Bearer | 认领一份配方 |
| GET | `/api/v1/qtdata/recipe-claims` | 身份云 Bearer | 我认领的 |
| GET | `/api/v1/qtdata/recipe-claims/{id}` | 身份云 Bearer | 单条，限本人，越权回 `403` |

身份云上游由 `QTDATA_API_BASE_URL`（默认 `https://api.quanttide.com`）派生为 `<base>/qtcloud-auth`。凭据缺失、过期、撤销回 `401`；上游不可用回 `502 IDENTITY_UNAVAILABLE`——按上游故障报，不自行放行。

## 验证结论不在这里

判定权归跑过一遍的验证方（量潮数据云）：它跑配方、留证据、在自己的库里记结论，qtdata 不接收写入、不留台账副本。所以这一层只有认领，没有「通过与不通过」，也没有写结论的凭据。
