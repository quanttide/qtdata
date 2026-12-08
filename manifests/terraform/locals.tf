locals {
  # 应用级资源命名：<app>-<env>（系统级资源由 quanttide-platform 管理）
  app_name_prefix = "${var.project}-${var.environment}"

  # 容器内可写目录：FC 只有 /tmp 可写，filestore 落这里（临时盘，重启即失）
  store_path = "/tmp/qtdata-store"
}
