"""Native Google Gemini API example for ThinkAPI (stdlib only, no extra packages).

Docs: https://thinkapi.ai/zh/docs/endpoints
"""

from __future__ import annotations

import json
import os
import urllib.parse
import urllib.request


def main() -> None:
    # Native Gemini uses <API_ROOT>/v1beta/models/{model}:generateContent
    api_root = os.environ["THINKAPI_API_ROOT"].rstrip("/")
    api_key = os.environ["THINKAPI_API_KEY"]
    model = urllib.parse.quote(os.environ["THINKAPI_MODEL"], safe="")

    url = f"{api_root}/v1beta/models/{model}:generateContent"
    payload = {
        "contents": [
            {"parts": [{"text": "Explain what X-Request-Id tracing is in one sentence."}]}
        ],
        "generationConfig": {"maxOutputTokens": 256},
    }

    req = urllib.request.Request(
        url,
        data=json.dumps(payload).encode("utf-8"),
        headers={
            "Content-Type": "application/json",
            "x-goog-api-key": api_key,
        },
        method="POST",
    )

    with urllib.request.urlopen(req, timeout=30) as resp:
        req_id = resp.headers.get("X-Request-Id")
        data = json.loads(resp.read().decode("utf-8"))

    print(f"X-Request-Id: {req_id}")
    candidates = data.get("candidates") or []
    parts = (candidates[0].get("content") or {}).get("parts", []) if candidates else []
    print("".join(p.get("text", "") for p in parts))


if __name__ == "__main__":
    main()
