locals {
  # 应用级资源命名：<app>-<env>（系统级资源由 quanttide-platform 管理）
  app_name_prefix = "${var.project}-${var.environment}"

  # 持久层桶名：内容与领域记录都落 OSS，容器内不再落业务数据
  store_bucket = var.store_bucket
}
