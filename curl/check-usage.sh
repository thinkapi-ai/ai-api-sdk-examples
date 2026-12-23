#!/usr/bin/env bash
set -euo pipefail
: "${THINKAPI_API_ROOT:?Set THINKAPI_API_ROOT}"
: "${THINKAPI_API_KEY:?Set THINKAPI_API_KEY}"
API_ROOT="${THINKAPI_API_ROOT%/}"

echo "=== GET /v1/usage (unbilled) ==="
curl -sS -H "Authorization: Bearer ${THINKAPI_API_KEY}" "${API_ROOT}/v1/usage"
echo -e "\n"

echo "=== GET /v1/models (unbilled) ==="
curl -sS -H "Authorization: Bearer ${THINKAPI_API_KEY}" "${API_ROOT}/v1/models"
echo ""
