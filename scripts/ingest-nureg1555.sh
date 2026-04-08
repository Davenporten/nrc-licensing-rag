#!/usr/bin/env bash
# Ingest NUREG-1555 Environmental Standard Review Plan into the regulations vector store.
#
# Usage:
#   ./scripts/ingest-nureg1555.sh                   # full ingest (resumable)
#   ./scripts/ingest-nureg1555.sh --dry-run         # extract only, no ingestion
#   ./scripts/ingest-nureg1555.sh --skip-download   # re-ingest from local PDF
#   ./scripts/ingest-nureg1555.sh --force           # re-ingest everything
#
# The script is safe to re-run — already-ingested sections are skipped via
# regulations/esrp/.progress.json. Delete that file to force a full re-ingest.
#
# Requirements:
#   - Backend running at http://localhost:8080
#   - Python venv at regulations/scripts/.venv

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PYTHON="$REPO_ROOT/regulations/scripts/.venv/bin/python"
INGEST_SCRIPT="$REPO_ROOT/regulations/scripts/ingest_nureg1555.py"
API_URL="${API_URL:-http://localhost:8080}"

if [ ! -f "$PYTHON" ]; then
  echo "ERROR: Python venv not found at $PYTHON"
  echo "Run: cd regulations/scripts && python -m venv .venv && .venv/bin/pip install -r requirements.txt"
  exit 1
fi

echo "==> Ingesting NUREG-1555 Environmental Standard Review Plan"
echo "    API: $API_URL"
echo "    Args: $*"
echo ""

"$PYTHON" "$INGEST_SCRIPT" --api-url "$API_URL" "$@"
