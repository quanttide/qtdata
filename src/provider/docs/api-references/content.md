# 内容下发

`GET /content` 一次下发数据 Lite 需要的全部内容：配方注册表（目录、归属、摘要、状态与六步实做方案同址）。

数据在持久层的 `content/recipes`：开发用 file 驱动（`QTCLOUD…` 同形的 `QTDATA_STORE_*` 配置），生产用 oss 驱动落桶。每次请求现读，改内容 = 改持久层里的那份数据，不发版、不重启，Lite 不用重新部署。

## 载荷

```json
{
  "version": 1,
  "recipes": [
    {
      "slug": "demo-alpha",
      "name": "示例配方甲",
      "belongsTo": "demo-group 示例分组",
      "summary": "示例摘要：这份配方只存在于文档里，值一律编造。",
      "status": "live",
      "steps": ["示例步骤一：探测数据源可达性", "示例步骤二：按字段映射取数"],
      "goal": "交付一份编造的数据集，用来演示载荷形状。",
      "slots": { "source": "输入数据源", "compute": "计算环境", "output": "输出载体" },
      "deployment": { "source": "示例来源", "compute": "示例容器", "output": "示例对象键" },
      "acceptance": [
        {
          "id": "demo-field-complete",
          "standard": "示例判定句：交付列的每个字段都有值。",
          "check": "示例检查：对交付文件逐列统计空值数。",
          "evidence": "示例证据：空值统计结果。"
        }
      ]
    }
  ]
}
```

| 字段 | 说明 |
|:-----|:-----|
| `version` | 载荷契约版本，当前 `1`。Lite 不认识的版本给提示，不猜字段 |
| `recipes[].slug` | 详情路由的唯一键（Lite 走 `/recipes/<slug>`） |
| `recipes[].belongsTo` | 所属打包单元，如 `demo-group 示例分组` |
| `recipes[].status` | `wip`（研发中）/ `live` |
| `recipes[].goal` | 目标：一句话说清这份配方交付什么 |
| `recipes[].slots` | 三个槽位名（输入数据源 / 计算环境 / 输出载体），方案固定这三个位置 |
| `recipes[].deployment` | 本单接入：换一个客户只改这段，验收标准不动 |
| `recipes[].acceptance[]` | 验收标准：`id` 稳定、`standard` 是判定句、`check` 是怎么判（可重跑）、`evidence` 是判完留什么 |
| `recipes[].steps` | 实做方案，按顺序的一串动作说明 |

## 响应

| 场景 | 状态码 | 响应体 |
|:-----|:-------|:-------|
| 正常 | `200` | 上面的载荷，`Content-Type: application/json; charset=utf-8` |
| 持久层没有注册表，或注册表不是 JSON 数组 | `503` | `{"error":"content unavailable"}` |

每次请求现读持久层，不缓存、不在启动时固化：改完持久层里的那份，下一次请求就是新内容，不发版、不重启。读不到或解析不了回 `503`，不拿空列表冒充「零条配方」。

## 跨域

允许浏览器直连（Lite 与 API 不同源）：回显 `Origin`，允许 `Authorization` 头，`OPTIONS` 预检返回 `204`。CORS 只是浏览器同源策略的配套，鉴权仍靠 JWT。

## 加一条配方

把注册表 JSON 追加一条记录，整份 PUT 回 `/content/recipes`（身份云 Bearer）。服务端先校验后写：整体是 JSON 数组（`null` 不算）、`slug` 非空且不重复、`status` 取 `wip`/`live`、`steps` 非空、验收标准 `id` 非空且配方内不重复；校验不过回 `400`，不落盘。

```bash
# 取底稿
curl -s https://api.quanttide.com/qtdata/content/recipes > recipes.json

# 写回（token 为身份云登录态），回执 {"count":2,"slugs":["demo-a","demo-b"]}
curl -X PUT https://api.quanttide.com/qtdata/content/recipes \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  --data-binary @recipes.json
```

不发版、不重启 provider，Lite 下一次请求就能读到。
