# qtdata-lite

量潮数据的 lite Web 端——轻量对外消费面，React 19 + TypeScript + Vite，按 qtclass lite 惯例初始化。

## 状态

骨架就位（外壳 + 路由 + 冒烟测试），**首个内容切片待定**，见 [ROADMAP.md](ROADMAP.md)。

## 命令

```bash
npm install
npm run dev      # 本地开发
npm test         # 冒烟测试
npm run build    # 产物 dist/
```

## 发布

推送 `lite/*` tag 触发 `.github/workflows/deploy-lite.yml`（构建 → OSS `qtdata-lite` → CDN 刷新）。发布前置见 ROADMAP。
