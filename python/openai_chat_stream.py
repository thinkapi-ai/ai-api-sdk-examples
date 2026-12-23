"""Streaming OpenAI Chat Completions example for ThinkAPI.

Works with GPT, DeepSeek, GLM, Kimi, xAI, and OpenAI-compatible service groups.
Install: pip install openai
"""

from __future__ import annotations

import os
from openai import OpenAI


def main() -> None:
    api_root = os.environ["THINKAPI_API_ROOT"].rstrip("/")
    api_key = os.environ["THINKAPI_API_KEY"]
    model = os.environ["THINKAPI_MODEL"]

    client = OpenAI(api_key=api_key, base_url=f"{api_root}/v1")

    stream = client.chat.completions.create(
        model=model,
        messages=[
            {"role": "system", "content": "You are a concise software engineering assistant."},
            {"role": "user", "content": "Give 3 tips for managing LLM API keys safely."},
        ],
        max_tokens=300,
        stream=True,
    )

    for chunk in stream:
        delta = chunk.choices[0].delta.content if chunk.choices else None
        if delta:
            print(delta, end="", flush=True)
    print()


if __name__ == "__main__":
    main()
