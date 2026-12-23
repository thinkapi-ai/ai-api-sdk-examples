"""Zero-dependency ThinkAPI gateway utilities: /v1/usage, /v1/models, and retry helper."""

from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
from typing import Any, Dict, Optional, Tuple


def request_with_retry(
    url: str,
    headers: Dict[str, str],
    payload: Optional[Dict[str, Any]] = None,
    max_retries: int = 2,
    timeout: float = 30.0,
) -> Tuple[int, Dict[str, str], Any]:
    """Send an HTTP request honoring ThinkAPI's X-Should-Retry and Retry-After headers."""
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req_headers = dict(headers)
    if data is not None:
        req_headers.setdefault("Content-Type", "application/json")

    for attempt in range(max_retries + 1):
        req = urllib.request.Request(
            url,
            data=data,
            headers=req_headers,
            method="POST" if data is not None else "GET",
        )
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                body = json.loads(resp.read().decode("utf-8"))
                return resp.status, dict(resp.headers.items()), body
        except urllib.error.HTTPError as exc:
            err_headers = dict(exc.headers.items())
            should_retry = err_headers.get("X-Should-Retry", "").lower() == "true"
            if should_retry and attempt < max_retries:
                delay = float(err_headers.get("Retry-After", str(1.5 * (attempt + 1))))
                time.sleep(min(delay, 10.0))
                continue
            raw = exc.read().decode("utf-8", errors="replace")
            try:
                body = json.loads(raw)
            except json.JSONDecodeError:
                body = {"raw": raw}
            return exc.code, err_headers, body

    raise RuntimeError("Unreachable retry loop termination")


def main() -> None:
    api_root = os.environ["THINKAPI_API_ROOT"].rstrip("/")
    api_key = os.environ["THINKAPI_API_KEY"]
    auth = {"Authorization": f"Bearer {api_key}"}

    for path in ("/v1/usage", "/v1/models"):
        status, headers, body = request_with_retry(f"{api_root}{path}", headers=auth)
        print(f"=== GET {path} (HTTP {status}, X-Request-Id={headers.get('X-Request-Id')}) ===")
        print(json.dumps(body, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
