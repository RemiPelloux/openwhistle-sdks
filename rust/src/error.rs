use std::fmt;

/// HTTP or transport error from the OpenWhistle API.
#[derive(Debug)]
pub struct OpenWhistleError {
    pub status: u16,
    pub message: String,
    pub detail: serde_json::Value,
}

impl OpenWhistleError {
    pub fn new(status: u16, message: String, detail: serde_json::Value) -> Self {
        Self {
            status,
            message,
            detail,
        }
    }
}

impl fmt::Display for OpenWhistleError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.message)
    }
}

impl std::error::Error for OpenWhistleError {}

impl From<reqwest::Error> for OpenWhistleError {
    fn from(e: reqwest::Error) -> Self {
        Self::new(
            0,
            e.to_string(),
            serde_json::Value::String(e.to_string()),
        )
    }
}
