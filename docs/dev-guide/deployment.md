# 部署

三个组件各自独立发版：provider 是 FC 容器函数，lite 是静态站，studio 是 Flutter Web。配方内容不随它们走——内容在持久层，导入一次即可生效。

## 部署位置

| 组件 | 产物 | 部署位置 | 入口 |
|:-----|:-----|:-----|:-----|
| provider | 容器镜像 | 阿里云 FC 函数（Terraform：`manifests/terraform`） | `https://api.quanttide.com/qtdata` |
| lite | Vite 静态站 | OSS 桶 `qtdata-lite` + CDN | `https://lite.data.quanttide.com` |
| studio | Flutter Web | OSS 桶 `qtdata-studio` + CDN | `https://studio.data.quanttide.com` |
| docs | MyST 静态站 | OSS 桶 `qtdata-docs` + CDN | `https://docs.data.quanttide.com` |
| 内容 | 配方注册表 JSON | OSS 桶 `qtdata-provider` 的 `content/recipes` | — |

## 发版

推 tag 触发对应流水线，tag 前缀即 scope：

```bash
qtcloud-devops release publish -v provider/v0.1.5   # FC 部署
qtcloud-devops release publish -v lite/v0.1.6       # 静态站上传
qtcloud-devops release publish -v studio/v0.1.2     # Flutter Web 上传
qtcloud-devops release publish -v docs/v0.1.0-alpha.1  # 文档站上传
```

内容有变动就发新版本，不复用已有 tag 重推部署。

## 上线一条配方

不发版、不重启，只导入数据：

```bash
# 生产：注册表写进桶
QTDATA_STORE_DRIVER=oss QTDATA_STORE_PATH=qtdata-provider \
QTDATA_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTDATA_OSS_ACCESS_KEY_ID=... QTDATA_OSS_ACCESS_KEY_SECRET=... \
go run ./cmd/qtdata-content -file recipes.json

# 核对持久层里那份
go run ./cmd/qtdata-content
```

导入前先 `-dry-run` 校验：slug 非空且不重复、整体是 JSON 数组。写入后配方站与观测面下一次请求就拿到新内容。

## 配置

provider 的配置项（文件或环境变量，环境变量优先）：

| 项 | 缺省 | 含义 |
|:---|:-----|:-----|
| `QTDATA_ADDR` | `:8000` | 监听地址 |
| `QTDATA_STORE_DRIVER` | `file` | `file` 落本地目录，`oss` 落桶（生产） |
| `QTDATA_STORE_PATH` | `data` | file 驱动是目录；oss 驱动是桶名 |
| `QTDATA_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | 对象存储端点 |
| `QTDATA_OSS_ACCESS_KEY_ID` / `_SECRET` | — | 对象存储凭据，只从 CI secrets 或环境注入 |
| `QTDATA_API_BASE_URL` | `https://api.quanttide.com` | 派生身份云上游 `<base>/qtcloud-auth` |
| `QTDATA_LOG_LEVEL` / `_FORMAT` | `info` / `text` | 日志 |

## 校验部署

- provider：`curl https://api.quanttide.com/qtdata/healthz` 回 `{"status":"ok"}`；`/content` 返回 `version:1` 与配方列表
- 静态站：入口 HTML 返回 200 且 `title` 与本次版本一致；CDN 刷新后重新抓一次
- 内容：线上的 `recipes` 与桶里那份逐字节一致（`ossutil cp oss://qtdata-provider/content/recipes.json` 后比对）
