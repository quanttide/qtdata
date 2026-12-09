# 配方认领与验收判定

路由前缀 `/api/v1/qtdata/recipe-claims`，落盘 `data/qtdata/recipe-claims.json`（集合名 `qtdata/recipe-claims`）。

**分工**：认领是企业侧动作（身份云端 Bearer）；验证结论由**量潮数据云**跑出来，用机器令牌写入。qtdata provider 只存证与公布，不代替验证方判。

配方契约本身由 `GET /content` 下发（见[内容](content.md)）；这一组接口记的是「某客户接了哪份配方」与「验收判到哪一步」。

## 字段

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:-----|:-----|
| `id` | string | 服务端分配 | 32 位十六进制 |
| `recipe` | string | 是 | 配方 slug，必须是内容里已上架的（未上架回 400） |
| `org` | string | 是 | 认领企业 / 项目名 |
| `source` / `compute` / `output` | string | 是 | 本单接入的三个槽位取值；换一个客户只改这三个 |
| `owner` / `username` | string | 服务端写入 | 认领人，身份云回填 |
| `created_at` | string | 服务端写入 | RFC3339 UTC |
| `marks` | object | 服务端写入 | 当前结论：验收标准 id → `{passed, by, at, evidence}`，`by` 是验证方 |
| `history` | array | 服务端写入 | 判定留痕：每次追加一条 `{criterion, passed, verifier, at, evidence}`，改判不覆盖 |
| `verified` / `progress` | bool / string | 服务端算出 | 契约里每条标准都由验证方判通过才 `verified`；`progress` 形如 `3/5` |

## 判定

`PUT /api/v1/qtdata/recipe-claims/{id}/acceptance`，**要机器令牌**（`QTDATA_API_TOKEN`），请求体：

```json
{"criterion": "coverage", "passed": true, "verifier": "qtcloud-data", "evidence": "列表页 24 条，命中 7 条，产出 7 条，差值 0"}
```

- 人身份写这条会回 `401`：验证结论只能来自跑过一遍的验证方，人手里不握这个写权限
- `criterion` 必须在契约的验收标准里，否则 `400`
- `evidence` **必填**：没留证的判定回 `400`——数据业务的验收靠跑一遍得结论，「我觉得通过了」不算
- `verifier` 缺省 `qtcloud-data`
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

## 凭据

| 动作 | 凭据 |
|:-----|:-----|
| 认领（POST）、读自己的认领（GET）、读单条（GET /{id}，限自己的） | 身份云 Bearer，回查 `<API_BASE>/qtcloud-auth/userinfo` |
| 全量台账（GET /all）、写验证结论（PUT /{id}/acceptance） | 机器令牌 `QTDATA_API_TOKEN` |

身份云上游由 `QTDATA_API_BASE_URL` 派生（`<base>/qtcloud-auth`），默认 `https://api.quanttide.com`。
