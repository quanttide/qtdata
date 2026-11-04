# qtdata-lite 路线图

## 当前状态（2026-11-02）

初始化完成：按 qtclass lite 惯例落骨架（外壳 + 路由 + 冒烟测试 + 部署工作流），首个内容切片待定。

## 下一步

- [ ] 定首个内容切片：lite 承载 qtdata 的哪一面（对外交付消费面），随首个业务场景定
- [ ] 首次发布前置（随首次发布做，不提前建）：
  - OSS 桶 `qtdata-lite`（静态托管 index.html/404.html、ACL public-read）
  - 域名 `lite.data.quanttide.com`（CNAME + 证书，照 qtclass lite 惯例）
  - 仓库 secrets `ALIYUN_ACCESS_KEY_ID/SECRET`（qtdata 仓现有 deploy-studio 已用同名 secrets，应已具备）
- [ ] 首个 `lite/v0.1.0` tag 发布并线上复核

## 边界

- 不新增学员面；不碰 qtclass 的 lite（两仓各自演进）
