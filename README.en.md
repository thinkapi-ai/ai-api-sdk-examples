# ai-api-sdk-examples

> **Multi-language SDK starter kit (Python, TypeScript, Go, curl)** for **[ThinkAPI](https://thinkapi.ai/en)** and unified AI model gateways — covering **OpenAI Responses & Chat Completions**, **Anthropic Messages (Claude)**, **Native Google Gemini**, **DeepSeek**, **xAI**, **GLM**, and **Kimi**.

[简体中文](./README.md) · **English** · [ThinkAPI Profile](https://github.com/thinkapi-ai) · [`thinkapi-cli`](https://github.com/thinkapi-ai/thinkapi-cli) · [`claude-code-codex-setup`](https://github.com/thinkapi-ai/claude-code-codex-setup)

---

## Included Starters

- **`python/`** — OpenAI Responses (`X-Request-Id` header), Chat streaming, Anthropic Claude streaming, stdlib Native Gemini, and `X-Should-Retry` / `/v1/usage` helper.
- **`typescript/`** — OpenAI SDK, Anthropic SDK, Native Gemini `fetch`, and unbilled `/v1/usage` + `/v1/models` check.
- **`go/`** — Zero-dependency `net/http` client supporting `usage`, `models`, `openai`, `anthropic`, and `gemini`, with `httptest` unit tests.
- **`curl/`** — Minimal shell scripts for all protocols.

## Quick Start

```bash
export THINKAPI_API_ROOT="<your-thinkapi-root-url>"
export THINKAPI_API_KEY="sk-ThinkAPI_xxxxxxxx"
export THINKAPI_MODEL="<model-id>"

# Python (zero-dependency usage & model list)
python3 python/gateway_utils.py

# Go (unit tests + live usage)
(cd go && go test -v ./... && go run . -mode usage)

# curl
./curl/check-usage.sh
```

## Links

- Register: [thinkapi.ai/auth/register](https://thinkapi.ai/auth/register)
- Docs: [thinkapi.ai/en/docs](https://thinkapi.ai/en/docs)
- Service Status: [thinkapi.ai/en/status](https://thinkapi.ai/en/status)
- Free Courses: [thinkapi.ai/en/learn](https://thinkapi.ai/en/learn)
