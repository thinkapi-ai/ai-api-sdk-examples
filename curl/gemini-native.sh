#!/usr/bin/env bash
set -euo pipefail
: "${THINKAPI_API_ROOT:?Set THINKAPI_API_ROOT}"
: "${THINKAPI_API_KEY:?Set THINKAPI_API_KEY}"
: "${THINKAPI_MODEL:?Set THINKAPI_MODEL}"
API_ROOT="${THINKAPI_API_ROOT%/}"

curl -sS -i "${API_ROOT}/v1beta/models/${THINKAPI_MODEL}:generateContent" \
  -H "x-goog-api-key: ${THINKAPI_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"contents":[{"parts":[{"text":"Compute 19 + 23 and explain briefly."}]}],"generationConfig":{"maxOutputTokens":256}}'
echo ""
