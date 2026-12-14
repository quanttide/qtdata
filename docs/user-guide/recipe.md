# 维护数据配方

配方内容不进代码：注册表整份存在 provider 的持久层，键为 `content/recipes`，`GET /content` 每次请求现读。仓库里没有配方本身，维护配方就是把整份注册表 PUT 回接口——不发版、不重启，配方站与观测面下一次请求就拿到新内容。

## 操作步骤

基址 `https://api.quanttide.com/qtdata`，写入要身份云 Bearer token。

1. 导出当前注册表做底稿：

```bash
curl -s https://api.quanttide.com/qtdata/content/recipes > recipes.json
```

2. 编辑 `recipes.json`。它是 JSON 数组，一条配方一个对象；字段含义与载荷契约（`version` 当前为 `1`）见 [API参考](../api-references/provider.md) 的“内容载荷”。

3. 写回。服务端先校验后写，校验不过回 `400` 且不落盘：

```bash
curl -X PUT https://api.quanttide.com/qtdata/content/recipes \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  --data-binary @recipes.json
```

成功回 `{"count":2,"slugs":["demo-a","demo-b"]}`，报出这次写入了几条。

4. 核对：再导出一次与本地比对，或看 `GET /content` 的下发载荷是否已是新内容。

## 校验规则

写入被拒的条件，命中任何一条都回 `400`、持久层不动：

- 整体是 JSON 数组，`null` 与对象不算
- `slug` 非空且全表唯一
- `status` 只取 `wip`（研发中）或 `live`
- `steps` 非空
- 验收标准 `id` 非空，且在本条配方内不重复

请求体上限 4 MiB，超限回 `413`。

## 编辑约定

- `slug` 全表唯一，是配方详情的路由键，也是认领记录引用的键。改 `slug` 等于换了一条配方，详情链接与已有认领都对不上。
- `acceptance[].id` 保持稳定：改判定文字可以，改 `id` 等于换了一条验收标准，历史结论就对不上了。
- `status` 取 `wip` 或 `live`；认领只受理 `live` 的配方。
- 测试与文档示例一律用 `demo-*` 编造数据，不拿线上配方、真实客户、真实链接当夹具。

## 边界

- 写入只走 `PUT /content/recipes`，没有第二条写路径。读不到回 `503`，不拿空列表冒充“零条配方”。
- 配方内容不进仓库、不进 provider 二进制（不使用 `go:embed`）：内容归数据、代码归代码，改一条配方不该发一版。
- 导入生效不需要重新部署配方站或观测面；发版只跟代码走，版本号与发布由用户决定。
- 公网入口依赖网关注册 `/qtdata/content/recipes` 的 PUT 路由；未注册前用 FC 直连地址写入。
