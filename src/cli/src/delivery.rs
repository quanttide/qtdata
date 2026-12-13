//! 交付清单：一次拆出多条交付物，落 `delivery/index.json` 与 `delivery/assets/<id>.json`。
//!
//! 重新拆解**不冲掉已验收的状态**——accept/reject 是流转结果，不能被再次 derive 抹掉。
use crate::contract::{DeliveryAsset, DeliveryIndex, DeliveryRef, DeliveryStatus};
use crate::derive::{self, Llm};
use crate::workspace::Workspace;

/// 拆交付清单并写盘；已存在的交付物只保留状态，不覆盖。
pub fn derive(llm: &dyn Llm, markdown: &str, ws: &Workspace) -> Result<DeliveryIndex, String> {
    ws.ensure_delivery_dir()?;

    let mut incoming: Vec<DeliveryAsset> =
        derive::parse::<Vec<DeliveryAsset>>(llm, markdown, "delivery", LIST_HINT)?;
    if incoming.is_empty() {
        return Err("拆出来的交付清单是空的，未落盘".into());
    }

    for asset in &mut incoming {
        if asset.id.trim().is_empty() {
            return Err("交付物缺 id，未落盘".into());
        }
        // 已验收的保持原状：状态与留痕不被重新拆解覆盖
        if let Some(existing) = ws.read_json::<DeliveryAsset>(&ws.delivery_asset_path(&asset.id))? {
            asset.status = existing.status;
            asset.history = existing.history;
        } else {
            asset.status = DeliveryStatus::Pending;
            asset.history.clear();
        }
    }

    // 索引：已有条目保状态，新条目补进来
    let mut index = ws
        .read_json::<DeliveryIndex>(&ws.delivery_index_path())?
        .unwrap_or_default();
    for asset in &incoming {
        ws.write_json(&ws.delivery_asset_path(&asset.id), asset)?;
        let entry = DeliveryRef {
            id: asset.id.clone(),
            name: asset.name.clone(),
            status: asset.status,
        };
        match index.items.iter_mut().find(|i| i.id == asset.id) {
            Some(found) => *found = entry,
            None => index.items.push(entry),
        }
    }
    ws.write_json(&ws.delivery_index_path(), &index)?;
    Ok(index)
}

const LIST_HINT: &str = r#"[{"id": string, "name": string, "acceptance": string, "evidence": string}]"#;

#[cfg(test)]
mod tests {
    use super::*;
    use crate::derive::Llm as _;
    use std::cell::RefCell;

    struct FakeLlm(RefCell<Option<String>>);
    impl Llm for FakeLlm {
        fn complete(&self, _p: &str) -> Result<String, String> {
            self.0.borrow_mut().take().ok_or_else(|| "mock 已用尽".into())
        }
    }

    fn scratch(name: &str) -> (Workspace, std::path::PathBuf) {
        let root = std::env::temp_dir().join(format!("qtdata-cli-{name}"));
        let _ = std::fs::remove_dir_all(&root);
        (crate::workspace::open_in(&root, "ws").unwrap(), root)
    }

    #[test]
    fn 拆解写索引与明细() {
        let (ws, root) = scratch("derive");
        let json = r#"[{"id":"d1","name":"清洗后数据集","acceptance":"缺失率≤30%","evidence":"质量报告"},
                       {"id":"d2","name":"处理日志","acceptance":"日志完整","evidence":"日志文件"}]"#;
        let llm = FakeLlm(RefCell::new(Some(json.into())));

        let index = derive(&llm, "# 交付物", &ws).unwrap();
        assert_eq!(index.items.len(), 2);
        assert_eq!(index.items[0].status, DeliveryStatus::Pending);
        assert!(ws.delivery_asset_path("d1").exists());
        assert!(ws.delivery_index_path().exists());

        let _ = std::fs::remove_dir_all(root);
    }

    #[test]
    fn 重新拆解不冲掉已验收状态() {
        let (ws, root) = scratch("keep");
        let first = r#"[{"id":"d1","name":"清洗后数据集","acceptance":"a","evidence":"e"}]"#;
        derive(&FakeLlm(RefCell::new(Some(first.into()))), "# 交付物", &ws).unwrap();
        ws.settle_delivery("d1", true, "抽检通过", 1_700_000_000).unwrap();

        // 同一条交付物再拆一次（名字变了）
        let second = r#"[{"id":"d1","name":"改名后的数据集","acceptance":"a2","evidence":"e2"}]"#;
        let index = derive(&FakeLlm(RefCell::new(Some(second.into()))), "# 交付物", &ws).unwrap();

        let asset: DeliveryAsset = ws.read_json(&ws.delivery_asset_path("d1")).unwrap().unwrap();
        assert_eq!(asset.name, "改名后的数据集", "内容更新");
        assert_eq!(asset.status, DeliveryStatus::Accepted, "状态保留");
        assert_eq!(asset.history.len(), 1, "留痕保留");
        assert_eq!(index.items[0].status, DeliveryStatus::Accepted);

        let _ = std::fs::remove_dir_all(root);
    }

    #[test]
    fn 空清单不落盘() {
        let (ws, root) = scratch("empty");
        let llm = FakeLlm(RefCell::new(Some("[]".into())));
        assert!(derive(&llm, "# 交付物", &ws).is_err());
        assert!(!ws.delivery_index_path().exists());
        let _ = std::fs::remove_dir_all(root);
    }
}
