#!/usr/bin/env bash
# Ingest all NUREG-0800 SRP sections into the regulations vector store.
#
# Usage:
#   ./scripts/ingest-regulations.sh                  # full ingest (resumable)
#   ./scripts/ingest-regulations.sh --dry-run        # download + extract only
#   ./scripts/ingest-regulations.sh --chapters 4 5   # specific chapters only
#   ./scripts/ingest-regulations.sh --skip-download  # re-ingest from local PDFs
#
# The script is safe to re-run — already-ingested PDFs are skipped via
# regulations/srp/.progress.json. Delete that file to force a full re-ingest.
#
# Requirements:
#   - Backend running at http://localhost:8080
#   - Python venv at regulations/scripts/.venv (run: cd regulations/scripts && python -m venv .venv && .venv/bin/pip install -r requirements.txt)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PYTHON="$REPO_ROOT/regulations/scripts/.venv/bin/python"
INGEST_SCRIPT="$REPO_ROOT/regulations/scripts/download_srp.py"
API_URL="${API_URL:-http://localhost:8080}"

if [ ! -f "$PYTHON" ]; then
  echo "ERROR: Python venv not found at $PYTHON"
  echo "Run: cd regulations/scripts && python -m venv .venv && .venv/bin/pip install -r requirements.txt"
  exit 1
fi

echo "==> Ingesting NUREG-0800 regulations"
echo "    API: $API_URL"
echo "    Args: $*"
echo ""

"$PYTHON" "$INGEST_SCRIPT" --api-url "$API_URL" "$@"
