# qtdata-lite 路线图

## 当前状态（2026-12-08）

壳化完成：配方内容全部由 provider 的 `GET /content` 下发（`services/content.ts` + `components/ContentGate.tsx`），页面改函数取数，仓内不再有配方数据文件。首个内容切片已上架并线上运行。

## 下一步

- [ ] 第二条配方：改 provider 的 `recipes.json` 发一版，验证 lite 不重部署即可见（壳化的验收动作）
- [ ] 详情页的动作区（现在只有步骤列表）：步骤可否带命令/截图，等第一条真实跑通后定
- [ ] 未登录时的配方可见性：现在全公开，是否区分免费/付费随业务口径定

## 边界

- 不新增学员面；不碰 qtclass 的 lite（两仓各自演进）
