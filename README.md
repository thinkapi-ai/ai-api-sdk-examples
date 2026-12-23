# ai-api-sdk-examples

> **Python / TypeScript / Go / curl 多语言 AI 大模型 API 中转接入实战模板** —— 面向 **[ThinkAPI](https://thinkapi.ai/zh)** 统一模型网关，覆盖 **OpenAI (Responses & Chat Completions)**、**Anthropic (Claude Messages)**、**Google Gemini 原生协议**，以及 **DeepSeek / xAI / GLM / Kimi**。

<p>
  <a href="https://thinkapi.ai/auth/register"><img src="https://img.shields.io/badge/ThinkAPI-%E7%AB%8B%E5%8D%B3%E6%B3%A8%E5%86%8C-315cf5?style=flat-square" alt="立即注册 ThinkAPI" /></a>
  <a href="https://thinkapi.ai/zh/docs/endpoints"><img src="https://img.shields.io/badge/Docs-%E6%8E%A5%E5%8F%A3%E7%AB%AF%E7%82%B9%E5%8F%82%E8%80%83-1e293b?style=flat-square" alt="接口端点参考" /></a>
  <a href="https://thinkapi.ai/zh/status"><img src="https://img.shields.io/badge/Status-24h%20%E5%AE%9E%E6%97%B6%E7%8A%B6%E6%80%81-10b981?style=flat-square" alt="24h 服务状态" /></a>
  <a href="https://thinkapi.ai/zh/learn"><img src="https://img.shields.io/badge/Learn-%E5%85%8D%E8%B4%B9%20AI%20%E8%AF%BE%E7%A8%8B-0ea5e9?style=flat-square" alt="免费 AI 课程" /></a>
</p>

**简体中文** · [English](./README.en.md) · [ThinkAPI 主页](https://github.com/thinkapi-ai) · [CLI 诊断工具 `thinkapi-cli`](https://github.com/thinkapi-ai/thinkapi-cli) · [Claude Code / Codex 接入工具](https://github.com/thinkapi-ai/claude-code-codex-setup)

---

## 目录一览

| 语言 | 目录 | 包含示例 |
| :--- | :--- | :--- |
| **Python** | [`python/`](./python/) | OpenAI Responses（含 `X-Request-Id`）、Chat 流式输出、Anthropic Claude 流式、Gemini 原生（零依赖）、`/v1/usage` + `X-Should-Retry` 重试封装 |
| **TypeScript** | [`typescript/`](./typescript/) | OpenAI SDK、Anthropic SDK、Gemini 原生 `fetch`、余额与模型列表查询 |
| **Go** | [`go/`](./go/) | 零依赖 `net/http` 客户端（支持 `usage` / `models` / `openai` / `anthropic` / `gemini` + 单元测试） |
| **Shell / curl** | [`curl/`](./curl/) | 余额与模型检查、OpenAI / Anthropic / Gemini 最小命令 |

---

## 准备工作

1. 在 [ThinkAPI 工作台 → API 密钥](https://thinkapi.ai/app/keys) 创建 API Key（`sk-ThinkAPI_…`）并复制账号专属的 **API 连接地址**。
2. 导出环境变量（参考 [`.env.example`](./.env.example)）：

```bash
export THINKAPI_API_ROOT="<你的-thinkapi-根地址>"
export THINKAPI_API_KEY="sk-ThinkAPI_xxxxxxxx"
export THINKAPI_MODEL="<model-id>"
```

> **Base URL 避坑提示**：
> - **OpenAI SDK（Python / TypeScript）** 需要传入 `<API_ROOT>/v1`
> - **Anthropic SDK（Claude）** 与 **Gemini 原生接口** 传入根地址 `<API_ROOT>`（不要多加 `/v1`）

---

## 快速运行

### Python

```bash
pip install -r python/requirements.txt

# 免费查询余额与可用模型（零依赖，无需 pip install）
python3 python/gateway_utils.py

# OpenAI Responses（打印 X-Request-Id）
python3 python/openai_responses.py

# OpenAI Chat 流式输出（适用于 GPT / DeepSeek / GLM / Kimi 等分组）
python3 python/openai_chat_stream.py

# Anthropic Messages 流式输出（Claude）
python3 python/anthropic_messages.py

# Native Gemini（零依赖标准库）
python3 python/gemini_native.py
```

### TypeScript（Node.js 20+）

```bash
cd typescript && npm install
npm run usage
npm run openai
npm run anthropic
npm run gemini
```

### Go（零第三方依赖）

```bash
cd go
go test -v ./...

go run . -mode usage
go run . -mode models
go run . -mode openai    -model "$THINKAPI_MODEL"
go run . -mode anthropic -model "$THINKAPI_MODEL"
go run . -mode gemini    -model "$THINKAPI_MODEL"
```

### curl

```bash
./curl/check-usage.sh
./curl/openai-responses.sh
./curl/anthropic-messages.sh
./curl/gemini-native.sh
```

---

## 生产接入最佳实践

- **记录 `X-Request-Id`**：每次请求均返回 32 位 `X-Request-Id`，在 [ThinkAPI 工作台](https://thinkapi.ai/app) 可精确定位耗时、Token 消耗（含缓存读写与推理 Token）与扣费明细。
- **按响应头优雅重试**：网关会在可重试异常中返回 `X-Should-Retry` 与 `Retry-After`（见 [`python/gateway_utils.py`](./python/gateway_utils.py)）。
- **按服务拆分 Key 与预算**：为开发、测试与生产环境签发独立 Key 并设置美元消费上限（[API 密钥管理](https://thinkapi.ai/app/keys)）。

---

## 相关链接

- **公开模型目录与价格（免登录）**：[thinkapi.ai/zh/pricing](https://thinkapi.ai/zh/pricing) · [立即注册](https://thinkapi.ai/auth/register)
- **官方文档与 SDK 指南**：[Python / TypeScript SDK 接入指南](https://thinkapi.ai/zh/guides/python-typescript-sdk) · [快速开始](https://thinkapi.ai/zh/docs/quick-start) · [认证与地址](https://thinkapi.ai/zh/docs/authentication) · [接口端点](https://thinkapi.ai/zh/docs/endpoints) · [计费说明](https://thinkapi.ai/zh/docs/billing)
- **专题接入方案**：[Claude API](https://thinkapi.ai/zh/solutions/claude-api) · [GPT API](https://thinkapi.ai/zh/solutions/gpt-api) · [Gemini API](https://thinkapi.ai/zh/solutions/gemini-api) · [DeepSeek / GLM / Kimi](https://thinkapi.ai/zh/solutions/domestic-models)
- **学习、合作与 AI 机读索引**：[免费 AI 学习中心](https://thinkapi.ai/zh/learn) · [邀请返利与合作计划](https://thinkapi.ai/zh/partners) · [`llms.txt`](https://thinkapi.ai/llms.txt)
- **支持与社区**：[24h 服务状态](https://thinkapi.ai/zh/status) · 邮箱 `support@thinkapi.ai` · QQ 群 `1121735697` · 微信 `_OnlyAppleCanDo`
