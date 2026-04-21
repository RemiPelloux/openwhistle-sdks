package openwhistle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client is a minimal OpenWhistle REST client (Bearer API key).
type Client struct {
	baseURL     string
	apiKey      string
	workspaceID string
	http        *http.Client
}

// NewClient returns a client with a 120s timeout. baseURL should have no trailing slash.
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 120 * time.Second},
	}
}

// WithWorkspace returns a shallow copy that sends X-Workspace-Id.
func (c *Client) WithWorkspace(workspaceID string) *Client {
	c2 := *c
	c2.workspaceID = workspaceID
	return &c2
}

func (c *Client) authHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if c.workspaceID != "" {
		req.Header.Set("X-Workspace-Id", c.workspaceID)
	}
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	c.authHeaders(req)
	return c.http.Do(req)
}

func parseAPIError(status int, body []byte) error {
	msg := http.StatusText(status)
	var wrap struct {
		Detail json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(body, &wrap) == nil && len(wrap.Detail) > 0 {
		var s string
		if json.Unmarshal(wrap.Detail, &s) == nil {
			msg = s
		} else {
			msg = string(wrap.Detail)
		}
		return &Error{StatusCode: status, Message: msg, Detail: wrap.Detail}
	}
	if len(body) > 0 {
		msg = string(body)
	}
	return &Error{StatusCode: status, Message: msg, Detail: body}
}

func (c *Client) getJSON(path string) (json.RawMessage, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if res.StatusCode >= 400 {
		return nil, parseAPIError(res.StatusCode, b)
	}
	return json.RawMessage(b), nil
}

func (c *Client) postJSON(path string, body any) (json.RawMessage, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, parseAPIError(res.StatusCode, b)
	}
	return json.RawMessage(b), nil
}

func (c *Client) patchJSON(path string, body any) (json.RawMessage, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPatch, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, parseAPIError(res.StatusCode, b)
	}
	return json.RawMessage(b), nil
}

func (c *Client) deleteNoContent(path string) error {
	req, err := http.NewRequest(http.MethodDelete, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	res, err := c.do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode == http.StatusNoContent || res.StatusCode < 400 {
		return nil
	}
	return parseAPIError(res.StatusCode, b)
}

// ListAgents GET /v1/agents
func (c *Client) ListAgents() (json.RawMessage, error) {
	return c.getJSON("/v1/agents")
}

// GetAgent GET /v1/agents/{id}
func (c *Client) GetAgent(agentID string) (json.RawMessage, error) {
	return c.getJSON("/v1/agents/" + url.PathEscape(agentID))
}

// CreateAgent POST /v1/agents
func (c *Client) CreateAgent(body any) (json.RawMessage, error) {
	return c.postJSON("/v1/agents", body)
}

// UpdateAgent PATCH /v1/agents/{id}
func (c *Client) UpdateAgent(agentID string, patch any) (json.RawMessage, error) {
	return c.patchJSON("/v1/agents/"+url.PathEscape(agentID), patch)
}

// DeleteAgent DELETE /v1/agents/{id}
func (c *Client) DeleteAgent(agentID string) error {
	return c.deleteNoContent("/v1/agents/" + url.PathEscape(agentID))
}

// CreateRun POST multipart: file + optional options JSON.
func (c *Client) CreateRun(agentID string, audio io.Reader, filename string, options map[string]any) (json.RawMessage, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(fw, audio); err != nil {
		return nil, err
	}
	if options != nil {
		oj, err := json.Marshal(options)
		if err != nil {
			return nil, err
		}
		if err := w.WriteField("options", string(oj)); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	path := fmt.Sprintf("/v1/agents/%s/runs", url.PathEscape(agentID))
	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, parseAPIError(res.StatusCode, b)
	}
	return json.RawMessage(b), nil
}

// ListRuns GET /v1/runs?limit=
func (c *Client) ListRuns(limit int) (json.RawMessage, error) {
	if limit <= 0 {
		limit = 50
	}
	return c.getJSON("/v1/runs?limit=" + strconv.Itoa(limit))
}

// ListAgentRuns GET /v1/agents/{id}/runs?limit=
func (c *Client) ListAgentRuns(agentID string, limit int) (json.RawMessage, error) {
	if limit <= 0 {
		limit = 50
	}
	p := fmt.Sprintf("/v1/agents/%s/runs?limit=%d", url.PathEscape(agentID), limit)
	return c.getJSON(p)
}

// GetRun GET /v1/runs/{id}
func (c *Client) GetRun(runID string) (json.RawMessage, error) {
	return c.getJSON("/v1/runs/" + url.PathEscape(runID))
}

// GetReportJSON GET /v1/runs/{id}/report.json
func (c *Client) GetReportJSON(runID string) (json.RawMessage, error) {
	return c.getJSON("/v1/runs/" + url.PathEscape(runID) + "/report.json")
}

// GetReportMarkdown GET /v1/runs/{id}/report.md
func (c *Client) GetReportMarkdown(runID string) (string, error) {
	req, err := http.NewRequest(
		http.MethodGet,
		c.baseURL+"/v1/runs/"+url.PathEscape(runID)+"/report.md",
		nil,
	)
	if err != nil {
		return "", err
	}
	c.authHeaders(req)
	req.Header.Set("Accept", "text/markdown, text/plain, */*")
	res, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	if res.StatusCode >= 400 {
		return "", parseAPIError(res.StatusCode, b)
	}
	return string(b), nil
}
