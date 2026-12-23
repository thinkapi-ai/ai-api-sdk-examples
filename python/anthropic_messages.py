"""Anthropic Messages API example for ThinkAPI (Claude service groups).

Install: pip install anthropic
Docs:    https://thinkapi.ai/zh/docs/endpoints
"""

from __future__ import annotations

import os
import anthropic


def main() -> None:
    # Important: Anthropic SDK appends /v1/messages automatically, so pass root URL WITHOUT /v1
    api_root = os.environ["THINKAPI_API_ROOT"].rstrip("/")
    if api_root.endswith("/v1"):
        api_root = api_root[:-3]
    api_key = os.environ["THINKAPI_API_KEY"]
    model = os.environ["THINKAPI_MODEL"]

    client = anthropic.Anthropic(api_key=api_key, base_url=api_root)

    with client.messages.stream(
        model=model,
        max_tokens=256,
        messages=[{"role": "user", "content": "Compute 19 + 23 and explain briefly."}],
    ) as stream:
        for text in stream.text_stream:
            print(text, end="", flush=True)
        final = stream.get_final_message()
    print(f"\n\nUsage: input={final.usage.input_tokens}, output={final.usage.output_tokens}")


if __name__ == "__main__":
    main()
