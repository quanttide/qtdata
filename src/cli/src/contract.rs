//! 四份契约的 schema。
//!
//! 依据仓内既有文档，不自造：
//! - `blueprint` 三段结构取自工作手册 `qtdata/data/blueprint.md`（数据契约 / 数据工作流 / 数据交付物）
//! - 契约指标与异常处理取自 `docs/dev-guide/requirement.md`（缺失率、数据量、字段完整性；重试/跳过/告警/自动适配）
//! - `scope` 字段取自工作手册 `qtdata/project/clarify.md`（数据大小、数据量、处理任务、交付周期、客户画像）
//! - `quotation` 的工时分项与付款计划、`delivery` 的 accept|reject 取自 ROADMAP 达成标志
//!
//! 校验口径：LLM 的输出必须能反序列成本模块的类型才落盘——「提示词已要求」不算校验。
use serde::{Deserialize, Serialize};

// ── 蓝图 ────────────────────────────────────────────────────────────────

/// 技术蓝图：和客户签署并需要核对的那部分。
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Blueprint {
    /// 一句话说清这份蓝图交付什么
    pub summary: String,

    /// 数据契约：指标 + 目标值；异常处理预案挂在指标上（契约-蓝图对应）
    #[serde(default)]
    pub contracts: Vec<ContractClause>,

    /// 数据工作流
    #[serde(default)]
    pub workflow: Vec<WorkflowStep>,

    /// 数据交付物（如 csv 格式的 xxx）
    #[serde(default)]
    pub deliverables: Vec<Deliverable>,

    /// 验收标准：技术验收与业务验收分开
    pub acceptance: Acceptance,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct ContractClause {
    /// 指标名，如「缺失率」「数据量」「字段完整性」
    pub metric: String,
    /// 目标值，如「≤30%」「≥100 万行」
    pub target: String,
    /// 该指标触发异常时的处理预案
    #[serde(default)]
    pub exception: Option<ExceptionPolicy>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct ExceptionPolicy {
    /// 异常类型，如「收入栏多打一个 0」
    pub trigger: String,
    /// 处理策略：重试 / 跳过 / 告警 / 自动适配
    pub strategy: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct WorkflowStep {
    pub name: String,
    #[serde(default)]
    pub detail: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Deliverable {
    pub name: String,
    /// 交付格式，如 csv / json / 报告
    #[serde(default)]
    pub format: String,
    #[serde(default)]
    pub detail: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Acceptance {
    /// 技术验收：验收 CUE / 结构
    pub technical: String,
    /// 业务验收：验收 HTML / 数据本身
    pub business: String,
}

// ── 范围 ────────────────────────────────────────────────────────────────

/// 项目范围：调研阶段定下来的边界。
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Scope {
    pub project: String,

    /// 数据大小（GB / TB）
    #[serde(default)]
    pub data_size: String,

    /// 数据量（百万 / 千万 / 亿）
    #[serde(default)]
    pub data_volume: String,

    /// 处理任务（采集 / 清洗 / 精炼）
    #[serde(default)]
    pub tasks: Vec<String>,

    /// 交付周期（周 / 月）
    #[serde(default)]
    pub timeline: String,

    /// 客户画像：那类客户、预算情况、沟通难易
    #[serde(default)]
    pub client_profile: String,

    /// 范围边界：做什么、不做什么
    #[serde(default)]
    pub boundaries: Vec<String>,

    /// 交付物清单
    #[serde(default)]
    pub deliverables: Vec<String>,
}

// ── 报价 ────────────────────────────────────────────────────────────────

/// 报价单：工时分项 + 总价 + 付款计划。
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Quotation {
    #[serde(default)]
    pub items: Vec<LineItem>,
    /// 总价（元）
    pub total: f64,
    #[serde(default)]
    pub payment_plan: Vec<PaymentMilestone>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct LineItem {
    pub item: String,
    /// 工时（人日）
    pub hours: f64,
    /// 单价（元/人日）
    pub rate: f64,
    #[serde(default)]
    pub note: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct PaymentMilestone {
    /// 如「首付款」「尾款」
    pub milestone: String,
    /// 占比（%）
    pub percent: f64,
    #[serde(default)]
    pub condition: String,
}

// ── 交付 ────────────────────────────────────────────────────────────────

/// 交付清单索引：`delivery/index.json`。
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Default)]
pub struct DeliveryIndex {
    #[serde(default)]
    pub items: Vec<DeliveryRef>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct DeliveryRef {
    pub id: String,
    pub name: String,
    pub status: DeliveryStatus,
}

/// 单个交付物：`delivery/assets/<id>.json`，带验收流转留痕。
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct DeliveryAsset {
    pub id: String,
    pub name: String,
    pub status: DeliveryStatus,
    #[serde(default)]
    pub acceptance: String,
    #[serde(default)]
    pub evidence: String,
    /// 状态流转留痕：谁在什么时候把它判成了什么
    #[serde(default)]
    pub history: Vec<StatusChange>,
}

#[derive(Debug, Clone, Copy, Serialize, Deserialize, PartialEq, Eq, Default)]
#[serde(rename_all = "snake_case")]
pub enum DeliveryStatus {
    #[default]
    Pending,
    Accepted,
    Rejected,
}

impl DeliveryStatus {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Pending => "pending",
            Self::Accepted => "accepted",
            Self::Rejected => "rejected",
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct StatusChange {
    /// Unix 秒
    pub at: u64,
    /// accepted / rejected
    pub action: String,
    #[serde(default)]
    pub note: String,
}

impl Blueprint {
    /// 给 LLM 的目标结构说明：字段清单，不含示例值
    pub fn schema_hint() -> &'static str {
        r#"{"summary": string, "contracts": [{"metric": string, "target": string,
 "exception": {"trigger": string, "strategy": "重试|跳过|告警|自动适配"}}],
 "workflow": [{"name": string, "detail": string}],
 "deliverables": [{"name": string, "format": string, "detail": string}],
 "acceptance": {"technical": string, "business": string}}"#
    }
}

impl Scope {
    pub fn schema_hint() -> &'static str {
        r#"{"project": string, "data_size": string, "data_volume": string,
 "tasks": [string], "timeline": string, "client_profile": string,
 "boundaries": [string], "deliverables": [string]}"#
    }
}

impl Quotation {
    pub fn schema_hint() -> &'static str {
        r#"{"items": [{"item": string, "hours": number, "rate": number, "note": string}],
 "total": number, "payment_plan": [{"milestone": string, "percent": number, "condition": string}]}"#
    }
}

impl DeliveryAsset {
    pub fn schema_hint() -> &'static str {
        r#"{"id": string, "name": string, "acceptance": string, "evidence": string}"#
    }
}
