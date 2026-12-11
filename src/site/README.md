# qtdata-site

量潮数据展示站，基于 React + TypeScript + Vite 构建。讲清量潮数据通过平台提供数据处理服务，服务对象与服务内容，以及标准与定制两种服务模式。

## 开发

```bash
# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 代码检查
npm run lint

# 构建生产版本
npm run build

# 预览生产版本
npm run preview
```

## 发布

推送 `site/*` tag 触发上线：构建静态站 → 上传 OSS 桶 `qtdata-site` → 刷新 CDN `data.quanttide.com`。流水线见 `.github/workflows/deploy-site.yml`。

## 技术栈

- React 19
- TypeScript
- Vite
- React Router（预留，多页面后引入）

## 项目结构

```
src/
├── App.tsx              # 主应用组件（首页五区块：首屏、服务对象、服务亮点、服务模式、页脚）
├── App.css              # 应用样式
├── index.css            # 全局样式
├── main.tsx             # 入口文件
└── vite-env.d.ts        # Vite 类型声明
docs/
└── index.md             # 首页设计定稿（定位、区块、内容来源、文案约束、验收标准）
```
