#!/usr/bin/env bash
# Ingest NRC Regulatory Guides Division 1 (RG 1.x) into the regulations vector store.
#
# Usage:
#   ./scripts/ingest-reg-guides.sh                   # full ingest (resumable)
#   ./scripts/ingest-reg-guides.sh --dry-run         # download + extract only
#   ./scripts/ingest-reg-guides.sh --skip-download   # re-ingest from local PDFs
#   ./scripts/ingest-reg-guides.sh --force           # re-ingest everything
#
# The script is safe to re-run — already-ingested guides are skipped via
# regulations/reg_guides/.progress.json. Delete that file to force a full re-ingest.
#
# Requirements:
#   - Backend running at http://localhost:8080
#   - Python venv at regulations/scripts/.venv

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PYTHON="$REPO_ROOT/regulations/scripts/.venv/bin/python"
INGEST_SCRIPT="$REPO_ROOT/regulations/scripts/ingest_reg_guides.py"
API_URL="${API_URL:-http://localhost:8080}"

if [ ! -f "$PYTHON" ]; then
  echo "ERROR: Python venv not found at $PYTHON"
  echo "Run: cd regulations/scripts && python -m venv .venv && .venv/bin/pip install -r requirements.txt"
  exit 1
fi

echo "==> Ingesting NRC Regulatory Guides Division 1 (RG 1.x)"
echo "    API: $API_URL"
echo "    Args: $*"
echo ""

"$PYTHON" "$INGEST_SCRIPT" --api-url "$API_URL" "$@"
