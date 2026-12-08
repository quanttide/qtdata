# qtdata-lite

量潮数据的 lite Web 端——轻量对外消费面，React 19 + TypeScript + Vite，按 qtclass lite 惯例初始化。

## 状态

只留壳：配方内容（目录、归属、摘要、状态、六步实做方案）全部由 `qtdata-provider` 的 `GET /content` 下发，本端不存任何配方数据。装载期给骨架，失败可重试，版本不兼容时给原因不猜字段。

当前上架一条：**获取麦肯锡官网的营销案例**（market-management 营销管理，`status: wip`）。改内容 = 改 provider 的 `internal/content/data/recipes.json` 再发一版 provider，本端不用重部署。

「我的」页已接入量潮账号（npm 包 `quanttide-auth`）：未登录显登录表单，已登录显账号信息与退出。

## 命令

```bash
npm install
npm run dev      # 本地开发
npm test         # 冒烟测试
npm run build    # 产物 dist/
```

本地开发默认取 `http://localhost:8000`（provider 默认端口）；指向线上用 `VITE_QTDATA_API_BASE_URL=https://api.quanttide.com/qtdata npm run dev`。

## 发布

推送 `lite/*` tag 触发 `.github/workflows/deploy-lite.yml`（构建 → OSS `qtdata-lite` → CDN 刷新）。发布前置见 ROADMAP。
