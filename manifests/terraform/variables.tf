variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtdata"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "image" {
  description = "FC 容器镜像（ACR 地址）。由 CI 注入"
  type        = string
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}

variable "store_bucket" {
  description = "持久层 OSS 桶：内容（配方注册表）与领域记录都落这里"
  type        = string
  default     = "qtdata-provider"
}

variable "oss_endpoint" {
  description = "OSS 端点"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "store_access_key_id" {
  description = "持久层 AccessKey ID（CI 从 org 级 secrets 注入，不入仓）"
  type        = string
  sensitive   = true
}

variable "store_access_key_secret" {
  description = "持久层 AccessKey Secret（CI 从 org 级 secrets 注入，不入仓）"
  type        = string
  sensitive   = true
}
