#!/usr/bin/env bash
set -euo pipefail
: "${THINKAPI_API_ROOT:?Set THINKAPI_API_ROOT}"
: "${THINKAPI_API_KEY:?Set THINKAPI_API_KEY}"
: "${THINKAPI_MODEL:?Set THINKAPI_MODEL}"
API_ROOT="${THINKAPI_API_ROOT%/}"

curl -sS -i "${API_ROOT}/v1/messages" \
  -H "x-api-key: ${THINKAPI_API_KEY}" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"${THINKAPI_MODEL}\",\"max_tokens\":256,\"messages\":[{\"role\":\"user\",\"content\":\"Compute 19 + 23 and explain briefly.\"}]}"
echo ""
