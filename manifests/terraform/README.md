# qtdata 部署选型（IaC）

对齐 qtclass / qtcloud-delib 的部署模式：应用级资源在本仓 terraform，系统级资源（API 网关、CDN、证书）由 `quanttide-platform` 管理。

## 部署选型

| 维度 | 选型 | 说明 |
|------|------|------|
| 服务端 | 阿里云 FC 3.0 容器（`qtdata-prod`） | `src/provider` 镜像，custom-container，端口 8000 |
| 镜像仓 | ACR `quanttide/qtdata-provider` | 个人版实例，PUBLIC，tag 随 `provider/v*` |
| 内容 | OSS 桶 `qtdata-provider` 的 `content/recipes` | `GET /content` 按请求读出，改内容 = 导入一次，不发版 |
| 存储 | 容器内 `/tmp/qtdata-store` | **临时盘，重启即失**；数据集/项目/任务 CRUD 不承诺持久，持久化待 S3 驱动 |
| 入口 | API 网关 `/qtdata`（系统级） | 由 `quanttide-platform/scripts/api-gateway/deploy.sh` 维护；FC 直连地址仅作排查 |

## 本 IaC 范围

- FC 函数 `qtdata-prod`（`fc.tf`）：镜像、端口、环境变量（`QTDATA_ADDR` / `QTDATA_STORE_PATH` / `QTDATA_LOG_FORMAT`）+ HTTP 触发器
- FC 默认 RAM 角色 `qtdata-prod-fc` 及其 VPC 策略挂载
- **不含** OSS、CDN、DNS、证书、API 网关（系统级，见 `quanttide-platform`）

## 部署流水线

`.github/workflows/deploy-provider.yml`，推送 tag `provider/*` 触发：

1. 质量门禁：`go vet ./...` + `go test ./...`
2. 构建镜像并推送 ACR（`quanttide/qtdata-provider:<tag>` 与 `:latest`）
3. `terraform apply`（state 在 `oss://quanttide-terraform-state/qtdata/terraform.tfstate`）

所需 secrets（org 级）：`ALIYUN_ACCESS_KEY_ID` / `ALIYUN_ACCESS_KEY_SECRET` / `ALIYUN_ACR_USERNAME` / `ALIYUN_ACR_PASSWORD` / `ALIYUN_ACR_REGISTRY`。

## 使用

```sh
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtdata/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan -var-file=terraform.tfvars
terraform apply -var-file=terraform.tfvars
```

## 关键操作记录

1. **ACR 仓库**：`quanttide/qtdata-provider` 由主账号创建（PUBLIC），CI 只推不建。
2. **容器可写目录**：FC 只有 `/tmp` 可写，`QTDATA_STORE_PATH` 必须指向 `/tmp` 下，否则 filestore 初始化失败、进程退出。
3. **网关白名单**：FC 触发器 `authType = anonymous`，公网可直连；对外入口仍以 API 网关 `/qtdata` 为准，直连地址只用于排查。
