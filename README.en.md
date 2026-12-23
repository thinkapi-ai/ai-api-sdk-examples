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

- Public Models & Pricing: [thinkapi.ai/en/pricing](https://thinkapi.ai/en/pricing) · Register: [thinkapi.ai/auth/register](https://thinkapi.ai/auth/register)
- SDK & API Docs: [Python / TypeScript SDK Guide](https://thinkapi.ai/en/guides/python-typescript-sdk) · [API Docs](https://thinkapi.ai/en/docs) · [All Client Guides](https://thinkapi.ai/en/guides)
- Solutions: [Claude API](https://thinkapi.ai/en/solutions/claude-api) · [GPT API](https://thinkapi.ai/en/solutions/gpt-api) · [Gemini API](https://thinkapi.ai/en/solutions/gemini-api) · [DeepSeek / GLM / Kimi](https://thinkapi.ai/en/solutions/domestic-models)
- Status, Learning & GEO: [24h Status](https://thinkapi.ai/en/status) · [Free Courses](https://thinkapi.ai/en/learn) · [Partners](https://thinkapi.ai/en/partners) · [`llms.txt`](https://thinkapi.ai/llms.txt)
