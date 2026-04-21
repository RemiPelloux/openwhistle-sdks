import { OpenWhistleError } from "./errors.js";

export interface OpenWhistleClientOptions {
  /** API root, e.g. https://api.example.com (no trailing slash) */
  baseUrl: string;
  /** Personal API key: owk_live_… */
  apiKey: string;
  /** Optional team workspace id (X-Workspace-Id) */
  workspaceId?: string;
  /** Override fetch (tests, proxies) */
  fetch?: typeof fetch;
}

type Json = Record<string, unknown> | unknown[] | string | number | boolean | null;

/**
 * Minimal OpenWhistle API client. Methods return parsed JSON bodies as `unknown`;
 * narrow or validate in your app as needed.
 */
export class OpenWhistleClient {
  private readonly baseUrl: string;
  private readonly apiKey: string;
  private readonly workspaceId?: string;
  private readonly fetchImpl: typeof fetch;

  constructor(opts: OpenWhistleClientOptions) {
    this.baseUrl = opts.baseUrl.replace(/\/$/, "");
    this.apiKey = opts.apiKey;
    this.workspaceId = opts.workspaceId;
    this.fetchImpl = opts.fetch ?? fetch;
  }

  private async request<T = Json>(
    method: string,
    path: string,
    init?: RequestInit & { jsonBody?: Json },
  ): Promise<T> {
    const { jsonBody, headers: userHeaders, body, ...rest } = init ?? {};
    const h = new Headers();
    h.set("Accept", "application/json");
    h.set("Authorization", `Bearer ${this.apiKey}`);
    if (this.workspaceId) h.set("X-Workspace-Id", this.workspaceId);
    if (jsonBody !== undefined) h.set("Content-Type", "application/json");
    if (userHeaders) {
      new Headers(userHeaders).forEach((v, k) => {
        if (v) h.set(k, v);
      });
    }
    const res = await this.fetchImpl(`${this.baseUrl}${path}`, {
      ...rest,
      method,
      headers: h,
      body: jsonBody !== undefined ? JSON.stringify(jsonBody) : body,
    });

    if (res.status === 204) return undefined as T;

    const text = await res.text();
    let parsed: unknown = text;
    if (text) {
      try {
        parsed = JSON.parse(text) as unknown;
      } catch {
        parsed = text;
      }
    }

    if (!res.ok) {
      const detail =
        typeof parsed === "object" && parsed !== null && "detail" in parsed
          ? (parsed as { detail: unknown }).detail
          : parsed;
      const msg =
        typeof detail === "string"
          ? detail
          : `HTTP ${res.status} ${res.statusText}`;
      throw new OpenWhistleError(msg, res.status, detail);
    }

    return parsed as T;
  }

  listAgents(): Promise<unknown> {
    return this.request("GET", "/v1/agents");
  }

  getAgent(agentId: string): Promise<unknown> {
    return this.request(
      "GET",
      `/v1/agents/${encodeURIComponent(agentId)}`,
    );
  }

  createAgent(body: Json): Promise<unknown> {
    return this.request("POST", "/v1/agents", { jsonBody: body });
  }

  updateAgent(agentId: string, patch: Json): Promise<unknown> {
    return this.request("PATCH", `/v1/agents/${encodeURIComponent(agentId)}`, {
      jsonBody: patch,
    });
  }

  deleteAgent(agentId: string): Promise<void> {
    return this.request("DELETE", `/v1/agents/${encodeURIComponent(agentId)}`);
  }

  /**
   * Multipart upload: `file` is sent as form field `file`; optional `options` is JSON string field.
   */
  createRun(
    agentId: string,
    file: Blob | File,
    options?: Record<string, unknown>,
    filename = "audio.wav",
  ): Promise<unknown> {
    const form = new FormData();
    form.append("file", file, filename);
    if (options !== undefined) {
      form.append("options", JSON.stringify(options));
    }
    return this.request("POST", `/v1/agents/${encodeURIComponent(agentId)}/runs`, {
      body: form,
    });
  }

  listRuns(limit = 50): Promise<unknown> {
    const q = new URLSearchParams({ limit: String(limit) });
    return this.request("GET", `/v1/runs?${q}`);
  }

  listAgentRuns(agentId: string, limit = 50): Promise<unknown> {
    const q = new URLSearchParams({ limit: String(limit) });
    return this.request(
      "GET",
      `/v1/agents/${encodeURIComponent(agentId)}/runs?${q}`,
    );
  }

  getRun(runId: string): Promise<unknown> {
    return this.request("GET", `/v1/runs/${encodeURIComponent(runId)}`);
  }

  getReportJson(runId: string): Promise<unknown> {
    return this.request("GET", `/v1/runs/${encodeURIComponent(runId)}/report.json`);
  }

  async getReportMarkdown(runId: string): Promise<string> {
    const path = `/v1/runs/${encodeURIComponent(runId)}/report.md`;
    const h = new Headers();
    h.set("Accept", "text/markdown, text/plain, */*");
    h.set("Authorization", `Bearer ${this.apiKey}`);
    if (this.workspaceId) h.set("X-Workspace-Id", this.workspaceId);
    const res = await this.fetchImpl(`${this.baseUrl}${path}`, { headers: h });
    const text = await res.text();
    if (!res.ok) {
      let detail: unknown = text;
      try {
        detail = JSON.parse(text) as unknown;
      } catch {
        /* plain error body */
      }
      const msg =
        typeof detail === "object" &&
        detail !== null &&
        "detail" in detail &&
        typeof (detail as { detail: unknown }).detail === "string"
          ? ((detail as { detail: string }).detail)
          : `HTTP ${res.status} ${res.statusText}`;
      throw new OpenWhistleError(msg, res.status, detail);
    }
    return text;
  }
}
