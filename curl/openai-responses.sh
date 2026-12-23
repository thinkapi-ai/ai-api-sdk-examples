#!/usr/bin/env bash
set -euo pipefail
: "${THINKAPI_API_ROOT:?Set THINKAPI_API_ROOT}"
: "${THINKAPI_API_KEY:?Set THINKAPI_API_KEY}"
: "${THINKAPI_MODEL:?Set THINKAPI_MODEL}"
API_ROOT="${THINKAPI_API_ROOT%/}"

curl -sS -i "${API_ROOT}/v1/responses" \
  -H "Authorization: Bearer ${THINKAPI_API_KEY}" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"${THINKAPI_MODEL}\",\"input\":\"Compute 19 + 23 and explain briefly.\",\"max_output_tokens\":256}"
echo ""
