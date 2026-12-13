//! LLM 拆解：Markdown → 提示词 → LLM → **反序列化校验** → 落盘。
//!
//! 旧实现只把 LLM 的原文写盘，字段全靠提示词约束；这里把校验放在写盘之前——
//! 解析不过就报错，一个字节都不落（ROADMAP 达成标志：不接受「提示词已要求」）。
use std::fs;
use std::path::Path;

use serde::de::DeserializeOwned;

/// LLM 抽象：测试注入 mock，不碰网络。
pub trait Llm {
    fn complete(&self, prompt: &str) -> Result<String, String>;
}

/// 真实实现，走 quanttide-agent。
///
/// 配置全部来自环境变量，不硬编码供应商：
/// - `QTDATA_LLM_API_KEY`（必需）
/// - `QTDATA_LLM_BASE_URL`（默认 `https://api.deepseek.com`）
/// - `QTDATA_LLM_MODEL`（默认 `deepseek-v4-flash`）
pub struct AgentLlm {
    client: quanttide_agent::llm::LLM,
}

impl AgentLlm {
    pub fn from_env() -> Result<Self, String> {
        let api_key = std::env::var("QTDATA_LLM_API_KEY")
            .or_else(|_| std::env::var("DEEPSEEK_API_KEY"))
            .map_err(|_| "QTDATA_LLM_API_KEY 未设置".to_string())?;
        let base_url =
            std::env::var("QTDATA_LLM_BASE_URL").unwrap_or_else(|_| "https://api.deepseek.com".into());
        let model =
            std::env::var("QTDATA_LLM_MODEL").unwrap_or_else(|_| "deepseek-v4-flash".into());
        Ok(Self {
            client: quanttide_agent::llm::LLM::new(&model, &base_url, &api_key),
        })
    }
}

impl Llm for AgentLlm {
    fn complete(&self, prompt: &str) -> Result<String, String> {
        use quanttide_agent::llm::CompleteOptions;
        use quanttide_agent::message::Message;

        let msg = Message::new("user", prompt);
        let opts = CompleteOptions {
            temperature: Some(0.1),
            ..Default::default()
        };
        self.client
            .complete(&[msg], opts)
            .map(|r| r.content)
            .map_err(|e| format!("llm: {e}"))
    }
}

/// 拆解并落盘：产出能反序列化成 `T` 的 JSON 才写。
///
/// `hint` 是目标结构（字段清单），`kind` 用于报错定位。
pub fn derive<T: DeserializeOwned>(
    llm: &dyn Llm,
    markdown: &str,
    kind: &str,
    hint: &str,
    path: &Path,
) -> Result<T, String> {
    let value = parse::<T>(llm, markdown, kind, hint)?;
    write_pretty(path, &value)?;
    Ok(value)
}

/// 只拆解不落盘——交付清单要拆成多个文件，由调用方决定怎么写。
pub fn parse<T: DeserializeOwned>(
    llm: &dyn Llm,
    markdown: &str,
    kind: &str,
    hint: &str,
) -> Result<T, String> {
    let prompt = format!(
        "把下面的 Markdown 拆解成结构化契约，只输出 JSON，不要解释、不要 markdown 代码围栏。\n\
         目标结构（字段必须齐全，缺失用空字符串或空数组）：\n{hint}\n\n\
         Markdown 内容：\n{markdown}"
    );
    let raw = llm.complete(&prompt)?;
    let json = strip_fence(&raw);

    serde_json::from_str(json)
        .map_err(|e| format!("{kind} 的 LLM 输出无法解析成契约，未落盘: {e}"))
}

/// LLM 常把 JSON 包在 ```json ... ``` 里，剥掉围栏。
fn strip_fence(raw: &str) -> &str {
    let trimmed = raw.trim();
    let without_open = match trimmed.strip_prefix("```json") {
        Some(rest) => rest,
        None => trimmed.strip_prefix("```").unwrap_or(trimmed),
    };
    without_open.strip_suffix("```").unwrap_or(without_open).trim()
}

fn write_pretty<T: serde::Serialize>(path: &Path, value: &T) -> Result<(), String> {
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent).map_err(|e| format!("建目录失败: {e}"))?;
    }
    let body = serde_json::to_string_pretty(value).map_err(|e| format!("序列化失败: {e}"))?;
    fs::write(path, body).map_err(|e| format!("写 {} 失败: {e}", path.display()))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::contract::{Blueprint, Scope};
    use std::cell::RefCell;

    /// mock：固定返回一段文本，不联网
    struct FakeLlm(RefCell<Option<String>>);

    impl Llm for FakeLlm {
        fn complete(&self, _prompt: &str) -> Result<String, String> {
            match self.0.borrow_mut().take() {
                Some(text) => Ok(text),
                None => Err("mock 已用尽".into()),
            }
        }
    }

    fn scratch(name: &str) -> std::path::PathBuf {
        let dir = std::env::temp_dir().join(format!("qtdata-cli-{name}"));
        let _ = fs::remove_dir_all(&dir);
        dir.join("blueprint.json")
    }

    #[test]
    fn 围栏内的合法输出能落盘() {
        let path = scratch("fence");
        let llm = FakeLlm(RefCell::new(Some(
            "```json\n{\"summary\":\"清洗问卷\",\"acceptance\":{\"technical\":\"CUE\",\"business\":\"HTML\"}}\n```".into(),
        )));
        let got: Blueprint = derive(&llm, "# 需求", "blueprint", Blueprint::schema_hint(), &path).unwrap();
        assert_eq!(got.summary, "清洗问卷");
        assert!(path.exists());
        let _ = fs::remove_file(&path);
    }

    #[test]
    fn 字段不全时解析失败且不落盘() {
        let path = scratch("bad");
        let llm = FakeLlm(RefCell::new(Some("{\"summary\":\"缺验收\"}".into())));
        let err = derive::<Blueprint>(&llm, "# 需求", "blueprint", Blueprint::schema_hint(), &path)
            .unwrap_err();
        assert!(err.contains("未落盘"), "报错要说明未落盘: {err}");
        assert!(!path.exists(), "解析失败不能留下文件");
    }

    #[test]
    fn LLM 输出完全不是 JSON 时报错() {
        let path = scratch("garbage");
        let llm = FakeLlm(RefCell::new(Some("我觉得这个需求挺好的".into())));
        assert!(derive::<Scope>(&llm, "# 需求", "scope", Scope::schema_hint(), &path).is_err());
        assert!(!path.exists());
    }

    #[test]
    fn 剥围栏函数() {
        assert_eq!(strip_fence("```json\n{}\n```"), "{}");
        assert_eq!(strip_fence("```\n{}\n```"), "{}");
        assert_eq!(strip_fence("  {}  "), "{}");
        assert_eq!(strip_fence("{\"a\":1}"), "{\"a\":1}");
    }
}
