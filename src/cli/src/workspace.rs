//! 工作空间：一个项目一个目录，契约按 ROADMAP 的结构落盘。
//!
//! ```text
//! data/qtdata/<workspace>/
//!   blueprint.json      技术蓝图（原计划 .cue，改为可 serde 校验的 JSON）
//!   scope.json
//!   quotation.json
//!   delivery/
//!     index.json
//!     assets/<id>.json
//! ```
use std::fs;
use std::path::{Path, PathBuf};

use crate::contract::{
    DeliveryAsset, DeliveryIndex, DeliveryStatus, StatusChange,
};

/// 根目录名（相对当前工作目录）
pub const ROOT: &str = "data/qtdata";

/// 打开工作空间；名字只允许 `[a-z0-9_-]`——既是命名规范，也挡掉路径穿越。
pub fn open(workspace: &str) -> Result<Workspace, String> {
    open_in(Path::new(ROOT), workspace)
}

/// 在指定根目录下打开（测试注入临时目录，不在仓库里建东西）。
pub fn open_in(root: &Path, workspace: &str) -> Result<Workspace, String> {
    if workspace.is_empty() {
        return Err("工作空间名不能为空".into());
    }
    if !workspace
        .chars()
        .all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || matches!(c, '-' | '_'))
    {
        return Err(format!(
            "工作空间名只允许小写字母、数字、- 和 _（收到 {workspace:?}）"
        ));
    }
    Ok(Workspace {
        dir: root.join(workspace),
        name: workspace.to_string(),
    })
}

pub struct Workspace {
    dir: PathBuf,
    name: String,
}

impl Workspace {
    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn dir(&self) -> &Path {
        &self.dir
    }

    pub fn blueprint_path(&self) -> PathBuf {
        self.dir.join("blueprint.json")
    }

    pub fn scope_path(&self) -> PathBuf {
        self.dir.join("scope.json")
    }

    pub fn quotation_path(&self) -> PathBuf {
        self.dir.join("quotation.json")
    }

    pub fn delivery_index_path(&self) -> PathBuf {
        self.dir.join("delivery").join("index.json")
    }

    pub fn delivery_asset_path(&self, id: &str) -> PathBuf {
        self.dir.join("delivery").join("assets").join(format!("{id}.json"))
    }

    /// 建目录（derive 时用）
    pub fn ensure_dir(&self) -> Result<(), String> {
        fs::create_dir_all(&self.dir).map_err(|e| format!("建目录失败: {e}"))
    }

    pub fn ensure_delivery_dir(&self) -> Result<(), String> {
        fs::create_dir_all(self.dir.join("delivery").join("assets"))
            .map_err(|e| format!("建目录失败: {e}"))
    }

    /// 列出所有工作空间（按目录名排序）
    pub fn list_all() -> Result<Vec<String>, String> {
        let root = Path::new(ROOT);
        if !root.exists() {
            return Ok(Vec::new());
        }
        let mut names: Vec<String> = fs::read_dir(root)
            .map_err(|e| format!("读 {ROOT} 失败: {e}"))?
            .filter_map(|entry| entry.ok())
            .filter(|entry| entry.path().is_dir())
            .filter_map(|entry| entry.file_name().to_str().map(str::to_string))
            .collect();
        names.sort();
        Ok(names)
    }

    /// 读一份契约；文件不存在给 None（命令据此提示「先 derive」）
    pub fn read_json<T: serde::de::DeserializeOwned>(&self, path: &Path) -> Result<Option<T>, String> {
        if !path.exists() {
            return Ok(None);
        }
        let raw = fs::read_to_string(path).map_err(|e| format!("读 {} 失败: {e}", path.display()))?;
        let value: T =
            serde_json::from_str(&raw).map_err(|e| format!("{} 解析失败: {e}", path.display()))?;
        Ok(Some(value))
    }

    pub fn write_json<T: serde::Serialize>(&self, path: &Path, value: &T) -> Result<(), String> {
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent).map_err(|e| format!("建目录失败: {e}"))?;
        }
        let body = serde_json::to_string_pretty(value).map_err(|e| format!("序列化失败: {e}"))?;
        fs::write(path, body).map_err(|e| format!("写 {} 失败: {e}", path.display()))
    }

    /// 交付物验收流转：改状态 + 留痕（ROADMAP 达成标志第 4 条）
    pub fn settle_delivery(
        &self,
        id: &str,
        accepted: bool,
        note: &str,
        now_unix: u64,
    ) -> Result<DeliveryAsset, String> {
        let asset_path = self.delivery_asset_path(id);
        let mut asset: DeliveryAsset = self
            .read_json(&asset_path)?
            .ok_or_else(|| format!("交付物 {id} 不存在（先 derive 再验收）"))?;

        let action = if accepted { "accepted" } else { "rejected" };
        asset.status = if accepted {
            DeliveryStatus::Accepted
        } else {
            DeliveryStatus::Rejected
        };
        asset.history.push(StatusChange {
            at: now_unix,
            action: action.to_string(),
            note: note.to_string(),
        });
        self.write_json(&asset_path, &asset)?;

        // 同步索引里的状态
        let index_path = self.delivery_index_path();
        if let Some(mut index) = self.read_json::<DeliveryIndex>(&index_path)? {
            for item in &mut index.items {
                if item.id == id {
                    item.status = asset.status;
                }
            }
            self.write_json(&index_path, &index)?;
        }
        Ok(asset)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::contract::{DeliveryIndex, DeliveryRef};

    #[test]
    fn 名字只允许安全字符() {
        assert!(open("price-indexer").is_ok());
        assert!(open("questionnare_cleaner").is_ok());
        assert!(open("../etc").is_err());
        assert!(open("a/b").is_err());
        assert!(open("").is_err());
        assert!(open("UPPER").is_err());
    }

    #[test]
    fn 契约路径落在工作空间下() {
        let ws = open("demo").unwrap();
        assert_eq!(ws.blueprint_path(), Path::new("data/qtdata/demo/blueprint.json"));
        assert_eq!(
            ws.delivery_asset_path("d1"),
            Path::new("data/qtdata/demo/delivery/assets/d1.json")
        );
    }

    #[test]
    fn 验收流转改状态并留痕() {
        let root = std::env::temp_dir().join("qtdata-cli-settle");
        let _ = fs::remove_dir_all(&root);
        let ws = open_in(&root, "demo").unwrap();
        ws.ensure_delivery_dir().unwrap();

        let asset = crate::contract::DeliveryAsset {
            id: "d1".into(),
            name: "清洗后的数据集".into(),
            status: crate::contract::DeliveryStatus::Pending,
            acceptance: "缺失率 ≤30%".into(),
            evidence: "质量报告".into(),
            history: vec![],
        };
        ws.write_json(&ws.delivery_asset_path("d1"), &asset).unwrap();

        let index = DeliveryIndex {
            items: vec![DeliveryRef {
                id: "d1".into(),
                name: "清洗后的数据集".into(),
                status: crate::contract::DeliveryStatus::Pending,
            }],
        };
        ws.write_json(&ws.delivery_index_path(), &index).unwrap();

        let settled = ws.settle_delivery("d1", true, "抽检通过", 1_700_000_000).unwrap();
        assert_eq!(settled.status, crate::contract::DeliveryStatus::Accepted);
        assert_eq!(settled.history.len(), 1);
        assert_eq!(settled.history[0].action, "accepted");

        let index: DeliveryIndex = ws.read_json(&ws.delivery_index_path()).unwrap().unwrap();
        assert_eq!(index.items[0].status, crate::contract::DeliveryStatus::Accepted);

        // 不存在的交付物给明确错误
        assert!(ws.settle_delivery("nope", true, "", 0).is_err());

        let _ = fs::remove_dir_all(&root);
    }
}
