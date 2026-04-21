use std::time::Duration;

use reqwest::blocking::{Client, Response};
use reqwest::{header, Method, StatusCode};
use serde_json::Value;

use crate::error::OpenWhistleError;

/// Blocking HTTP client for the OpenWhistle API (`/v1/…`).
pub struct OpenWhistleClient {
    base_url: String,
    api_key: String,
    workspace_id: Option<String>,
    http: Client,
}

impl OpenWhistleClient {
    /// `base_url` without trailing slash; `api_key` is `owk_live_…`.
    pub fn new(base_url: impl Into<String>, api_key: impl Into<String>) -> Self {
        Self::with_workspace(base_url, api_key, None::<String>)
    }

    pub fn with_workspace(
        base_url: impl Into<String>,
        api_key: impl Into<String>,
        workspace_id: Option<impl Into<String>>,
    ) -> Self {
        let base_url = base_url.into().trim_end_matches('/').to_string();
        let http = Client::builder()
            .timeout(Duration::from_secs(120))
            .build()
            .expect("reqwest client");
        Self {
            base_url,
            api_key: api_key.into(),
            workspace_id: workspace_id.map(Into::into),
            http,
        }
    }

    fn apply_auth(&self, mut req: reqwest::blocking::RequestBuilder) -> reqwest::blocking::RequestBuilder {
        req = req
            .header(header::ACCEPT, "application/json")
            .header(
                header::AUTHORIZATION,
                format!("Bearer {}", self.api_key),
            );
        if let Some(ref ws) = self.workspace_id {
            req = req.header("X-Workspace-Id", ws);
        }
        req
    }

    fn map_http_error(status: StatusCode, body: &str) -> OpenWhistleError {
        let detail: Value = serde_json::from_str(body)
            .unwrap_or_else(|_| Value::String(body.to_string()));
        let message = detail
            .get("detail")
            .map(|d| {
                if let Some(s) = d.as_str() {
                    s.to_string()
                } else {
                    d.to_string()
                }
            })
            .unwrap_or_else(|| {
                format!(
                    "HTTP {} {}",
                    status.as_u16(),
                    status.canonical_reason().unwrap_or("")
                )
            });
        OpenWhistleError::new(status.as_u16(), message, detail)
    }

    fn handle_response(res: Response) -> Result<Value, OpenWhistleError> {
        let status = res.status();
        if status == StatusCode::NO_CONTENT {
            return Ok(Value::Null);
        }
        let text = res.text()?;
        if !status.is_success() {
            return Err(Self::map_http_error(status, &text));
        }
        if text.is_empty() {
            return Ok(Value::Null);
        }
        serde_json::from_str(&text).map_err(|e| {
            OpenWhistleError::new(
                status.as_u16(),
                e.to_string(),
                Value::String(text.clone()),
            )
        })
    }

    fn request_json(
        &self,
        method: Method,
        path: &str,
        body: Option<Value>,
    ) -> Result<Value, OpenWhistleError> {
        let url = format!("{}{}", self.base_url, path);
        let mut req = self.http.request(method, &url);
        req = self.apply_auth(req);
        if let Some(json) = body {
            req = req
                .header(header::CONTENT_TYPE, "application/json")
                .body(json.to_string());
        }
        Self::handle_response(req.send()?)
    }

    pub fn list_agents(&self) -> Result<Value, OpenWhistleError> {
        self.request_json(Method::GET, "/v1/agents", None)
    }

    pub fn get_agent(&self, agent_id: &str) -> Result<Value, OpenWhistleError> {
        let path = format!(
            "/v1/agents/{}",
            urlencoding::encode(agent_id)
        );
        self.request_json(Method::GET, &path, None)
    }

    pub fn create_agent(&self, body: Value) -> Result<Value, OpenWhistleError> {
        self.request_json(Method::POST, "/v1/agents", Some(body))
    }

    pub fn update_agent(&self, agent_id: &str, patch: Value) -> Result<Value, OpenWhistleError> {
        let path = format!(
            "/v1/agents/{}",
            urlencoding::encode(agent_id)
        );
        self.request_json(Method::PATCH, &path, Some(patch))
    }

    pub fn delete_agent(&self, agent_id: &str) -> Result<(), OpenWhistleError> {
        let path = format!(
            "/v1/agents/{}",
            urlencoding::encode(agent_id)
        );
        let url = format!("{}{}", self.base_url, path);
        let req = self.apply_auth(self.http.delete(url));
        let res = req.send()?;
        let status = res.status();
        if status == StatusCode::NO_CONTENT {
            return Ok(());
        }
        let text = res.text()?;
        if status.is_success() {
            return Ok(());
        }
        Err(Self::map_http_error(status, &text))
    }

    pub fn create_run(
        &self,
        agent_id: &str,
        file: &[u8],
        filename: &str,
        options: Option<Value>,
    ) -> Result<Value, OpenWhistleError> {
        let path = format!(
            "/v1/agents/{}/runs",
            urlencoding::encode(agent_id)
        );
        let url = format!("{}{}", self.base_url, path);
        let mut form = reqwest::blocking::multipart::Form::new()
            .part(
                "file",
                reqwest::blocking::multipart::Part::bytes(file.to_vec()).file_name(filename.to_string()),
            );
        if let Some(opts) = options {
            form = form.text("options", opts.to_string());
        }
        let req = self.apply_auth(self.http.post(url).multipart(form));
        Self::handle_response(req.send()?)
    }

    pub fn list_runs(&self, limit: u32) -> Result<Value, OpenWhistleError> {
        let path = format!("/v1/runs?limit={}", limit);
        self.request_json(Method::GET, &path, None)
    }

    pub fn list_agent_runs(&self, agent_id: &str, limit: u32) -> Result<Value, OpenWhistleError> {
        let path = format!(
            "/v1/agents/{}/runs?limit={}",
            urlencoding::encode(agent_id),
            limit
        );
        self.request_json(Method::GET, &path, None)
    }

    pub fn get_run(&self, run_id: &str) -> Result<Value, OpenWhistleError> {
        let path = format!(
            "/v1/runs/{}",
            urlencoding::encode(run_id)
        );
        self.request_json(Method::GET, &path, None)
    }

    pub fn get_report_json(&self, run_id: &str) -> Result<Value, OpenWhistleError> {
        let path = format!(
            "/v1/runs/{}/report.json",
            urlencoding::encode(run_id)
        );
        self.request_json(Method::GET, &path, None)
    }

    pub fn get_report_markdown(&self, run_id: &str) -> Result<String, OpenWhistleError> {
        let path = format!(
            "/v1/runs/{}/report.md",
            urlencoding::encode(run_id)
        );
        let url = format!("{}{}", self.base_url, path);
        let req = self
            .apply_auth(self.http.get(url))
            .header(header::ACCEPT, "text/markdown, text/plain, */*");
        let res = req.send()?;
        let status = res.status();
        let text = res.text()?;
        if status.is_success() {
            return Ok(text);
        }
        Err(Self::map_http_error(status, &text))
    }
}
