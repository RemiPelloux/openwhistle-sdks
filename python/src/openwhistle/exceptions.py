from __future__ import annotations

from typing import Any


class OpenWhistleError(Exception):
    """HTTP error from the OpenWhistle API."""

    def __init__(self, message: str, status_code: int, detail: Any = None) -> None:
        super().__init__(message)
        self.status_code = status_code
        self.detail = detail
