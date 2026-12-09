# 配方认领与验收判定

路由前缀 `/api/v1/qtdata/recipe-claims`，落盘 `data/qtdata/recipe-claims.json`（集合名 `qtdata/recipe-claims`）。

配方契约本身由 `GET /content` 下发（见[内容](content.md)）；这一组接口记的是「某客户接了哪份配方」与「验收判到哪一步」。

## 字段

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:-----|:-----|
| `id` | string | 服务端分配 | 32 位十六进制 |
| `recipe` | string | 是 | 配方 slug，必须是内容里已上架的（未上架回 400） |
| `org` | string | 是 | 认领企业 / 项目名 |
| `source` / `compute` / `output` | string | 是 | 本单接入的三个槽位取值；换一个客户只改这三个 |
| `by` | string | 否 | 认领人 |
| `created_at` | string | 服务端写入 | RFC3339 UTC |
| `marks` | object | 服务端写入 | 当前结论：验收标准 id → `{passed, by, at, evidence}` |
| `history` | array | 服务端写入 | 判定留痕：每次判定追加一条，改判不覆盖 |

## 判定

`PUT /api/v1/qtdata/recipe-claims/{id}/acceptance`，请求体：

```json
{"criterion": "coverage", "passed": true, "by": "跑批脚本", "evidence": "列表页 24 条，命中 7 条，产出 7 条，差值 0"}
```

- `evidence` **必填**：没留证的判定回 `400`——数据业务的验收靠跑一遍得结论，「我觉得通过了」不算
- 改判不覆盖：`marks` 只留当前结论，`history` 追加，先前的判定与证据一并留着

## 调用

```bash
# 认领一份配方
curl -s -X POST http://127.0.0.1:8000/api/v1/qtdata/recipe-claims \
  -d '{"recipe":"market-management","org":"某企业","source":"…","compute":"…","output":"…","by":"负责人"}'

# 落一条判定
curl -s -X PUT http://127.0.0.1:8000/api/v1/qtdata/recipe-claims/<id>/acceptance \
  -d '{"criterion":"fields","passed":true,"by":"跑批","evidence":"7 条都有发布日期"}'
```

跑批脚本 `scripts/run-recipe-market-management.mjs` 就是按这组接口把五条判定的证据写回去的。

## 待办

接口目前无鉴权，与仓内其他 CRUD 同级别：`by` 由调用方自报。身份接入（谁认领、谁判定，由身份云回填）是下一步，做法照 qtconsult provider 的 `/claims` 回查 `qtcloud-auth/userinfo`。
