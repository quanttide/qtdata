# ============================================================
# provider（qtdata 数据面）—— 阿里云 FC 3.0 容器部署
# 内容（GET /content）仓内自持、go:embed 原样下发；数据集 / 项目 / 任务 CRUD 落 filestore。
# 容器内只有 /tmp 可写，store 落 /tmp/qtdata-store：实例重启即失，持久化待 S3 驱动（见 provider 路线图）。
# ============================================================

# FC 默认角色：允许 FC 服务挂载弹性网卡访问 VPC（应用级）
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（qtdata）"
}

resource "alicloud_ram_role_policy_attachment" "fc_vpc" {
  policy_name = "AliyunECSNetworkInterfaceManagementAccess"
  policy_type = "System"
  role_name   = alicloud_ram_role.fc.role_name
}

resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "qtdata 数据面（仓内自持内容 + 数据集/项目/任务 CRUD）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8000
  }

  environment_variables = {
    QTDATA_ADDR       = ":8000"
    QTDATA_STORE_PATH = local.store_path
    QTDATA_LOG_FORMAT = "json"
    # 认领走身份云（<base>/qtcloud-auth），验证结论与台账走机器令牌
    QTDATA_API_BASE_URL = "https://api.quanttide.com"
    QTDATA_API_TOKEN    = var.api_token
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
