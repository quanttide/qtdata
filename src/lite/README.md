# qtdata-lite

量潮数据的 lite Web 端——轻量对外消费面，React 19 + TypeScript + Vite，按 qtclass lite 惯例初始化。

## 状态

首个内容切片已上架：**获取麦肯锡官网的营销案例**（market-management 营销管理，待分解），见 [ROADMAP.md](ROADMAP.md)。

「我的」页已接入量潮账号（npm 包 `quanttide-auth`）：未登录显登录表单，已登录显账号信息与退出。

## 命令

```bash
npm install
npm run dev      # 本地开发
npm test         # 冒烟测试
npm run build    # 产物 dist/
```

## 发布

推送 `lite/*` tag 触发 `.github/workflows/deploy-lite.yml`（构建 → OSS `qtdata-lite` → CDN 刷新）。发布前置见 ROADMAP。
