"""OpenAI Responses API example for ThinkAPI with X-Request-Id tracing.

Install: pip install openai
Docs:    https://thinkapi.ai/zh/docs/endpoints
"""

from __future__ import annotations

import os
from openai import OpenAI


def main() -> None:
    api_root = os.environ["THINKAPI_API_ROOT"].rstrip("/")
    api_key = os.environ["THINKAPI_API_KEY"]
    model = os.environ["THINKAPI_MODEL"]

    # OpenAI-compatible SDKs expect <API_ROOT>/v1
    client = OpenAI(api_key=api_key, base_url=f"{api_root}/v1")

    raw = client.responses.with_raw_response.create(
        model=model,
        input="用一句话总结统一 AI 模型网关的价值。",
        max_output_tokens=256,
    )
    request_id = raw.headers.get("x-request-id")
    response = raw.parse()

    print(f"X-Request-Id: {request_id}")
    print(response.output_text)


if __name__ == "__main__":
    main()
