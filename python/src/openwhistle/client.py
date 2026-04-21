from __future__ import annotations

import json
from typing import Any, BinaryIO, Mapping, MutableMapping

import httpx

from openwhistle.exceptions import OpenWhistleError


class OpenWhistleClient:
    """Minimal OpenWhistle REST client (Bearer API key)."""

    def __init__(
        self,
        *,
        base_url: str,
        api_key: str,
        workspace_id: str | None = None,
        timeout: float = 120.0,
    ) -> None:
        self._base = base_url.rstrip("/")
        self._api_key = api_key
        self._workspace_id = workspace_id
        self._client = httpx.Client(timeout=timeout)

    def close(self) -> None:
        self._client.close()

    def __enter__(self) -> OpenWhistleClient:
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()

    def _headers(self, extra: Mapping[str, str] | None = None) -> dict[str, str]:
        h: dict[str, str] = {
            "Accept": "application/json",
            "Authorization": f"Bearer {self._api_key}",
        }
        if self._workspace_id:
            h["X-Workspace-Id"] = self._workspace_id
        if extra:
            h.update(extra)
        return h

    def _raise_for_status(self, r: httpx.Response) -> None:
        if r.is_success:
            return
        detail: Any
        try:
            detail = r.json()
        except json.JSONDecodeError:
            detail = r.text
        msg = str(detail)
        if isinstance(detail, dict) and "detail" in detail:
            d = detail["detail"]
            msg = d if isinstance(d, str) else str(d)
        raise OpenWhistleError(msg, r.status_code, detail)

    def list_agents(self) -> Any:
        r = self._client.get(f"{self._base}/v1/agents", headers=self._headers())
        self._raise_for_status(r)
        return r.json()

    def get_agent(self, agent_id: str) -> Any:
        r = self._client.get(
            f"{self._base}/v1/agents/{agent_id}",
            headers=self._headers(),
        )
        self._raise_for_status(r)
        return r.json()

    def create_agent(self, body: MutableMapping[str, Any] | dict[str, Any]) -> Any:
        r = self._client.post(
            f"{self._base}/v1/agents",
            headers=self._headers({"Content-Type": "application/json"}),
            json=body,
        )
        self._raise_for_status(r)
        return r.json()

    def update_agent(
        self,
        agent_id: str,
        patch: MutableMapping[str, Any] | dict[str, Any],
    ) -> Any:
        r = self._client.patch(
            f"{self._base}/v1/agents/{agent_id}",
            headers=self._headers({"Content-Type": "application/json"}),
            json=patch,
        )
        self._raise_for_status(r)
        return r.json()

    def delete_agent(self, agent_id: str) -> None:
        r = self._client.delete(
            f"{self._base}/v1/agents/{agent_id}",
            headers=self._headers(),
        )
        self._raise_for_status(r)

    def create_run(
        self,
        agent_id: str,
        file: BinaryIO,
        *,
        filename: str = "audio.wav",
        content_type: str = "application/octet-stream",
        options: Mapping[str, Any] | None = None,
    ) -> Any:
        data: dict[str, Any] = {}
        if options is not None:
            data["options"] = json.dumps(dict(options))
        files = {"file": (filename, file, content_type)}
        r = self._client.post(
            f"{self._base}/v1/agents/{agent_id}/runs",
            headers=self._headers(),
            data=data,
            files=files,
        )
        self._raise_for_status(r)
        return r.json()

    def list_runs(self, limit: int = 50) -> Any:
        r = self._client.get(
            f"{self._base}/v1/runs",
            headers=self._headers(),
            params={"limit": limit},
        )
        self._raise_for_status(r)
        return r.json()

    def list_agent_runs(self, agent_id: str, limit: int = 50) -> Any:
        r = self._client.get(
            f"{self._base}/v1/agents/{agent_id}/runs",
            headers=self._headers(),
            params={"limit": limit},
        )
        self._raise_for_status(r)
        return r.json()

    def get_run(self, run_id: str) -> Any:
        r = self._client.get(
            f"{self._base}/v1/runs/{run_id}",
            headers=self._headers(),
        )
        self._raise_for_status(r)
        return r.json()

    def get_report_json(self, run_id: str) -> Any:
        r = self._client.get(
            f"{self._base}/v1/runs/{run_id}/report.json",
            headers=self._headers(),
        )
        self._raise_for_status(r)
        return r.json()

    def get_report_markdown(self, run_id: str) -> str:
        r = self._client.get(
            f"{self._base}/v1/runs/{run_id}/report.md",
            headers=self._headers({"Accept": "text/markdown, text/plain, */*"}),
        )
        self._raise_for_status(r)
        return r.text
