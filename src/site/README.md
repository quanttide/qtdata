# qtdata-site

量潮数据展示站，基于 React + TypeScript + Vite 构建。讲清量潮数据通过平台提供数据处理服务，以及有现成配方与没有配方两种交付路径的差别。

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
├── App.tsx              # 主应用组件（首页九区块：首屏、两种交付路径、服务对象、合作流程、交付物、服务规模、项目案例、常见问题、页脚）
├── App.css              # 应用样式
├── index.css            # 全局样式
├── main.tsx             # 入口文件
└── vite-env.d.ts        # Vite 类型声明
docs/
└── index.md             # 首页设计定稿（定位、区块、内容来源、文案约束、验收标准）
```
