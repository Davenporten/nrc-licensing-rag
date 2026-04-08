#!/usr/bin/env bash
# Ingest 10 CFR Parts 50, 52, and 100 into the regulations vector store.
#
# Usage:
#   ./scripts/ingest-10cfr.sh                    # ingest all three parts
#   ./scripts/ingest-10cfr.sh --parts 50 52      # specific parts only
#   ./scripts/ingest-10cfr.sh --dry-run          # parse only, no ingestion
#   ./scripts/ingest-10cfr.sh --force            # re-ingest everything
#
# The script is safe to re-run — already-ingested sections are skipped via
# regulations/cfr/.progress.json. Delete that file to force a full re-ingest.
#
# Requirements:
#   - Backend running at http://localhost:8080
#   - Python venv at regulations/scripts/.venv

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PYTHON="$REPO_ROOT/regulations/scripts/.venv/bin/python"
INGEST_SCRIPT="$REPO_ROOT/regulations/scripts/ingest_10cfr.py"
API_URL="${API_URL:-http://localhost:8080}"

if [ ! -f "$PYTHON" ]; then
  echo "ERROR: Python venv not found at $PYTHON"
  echo "Run: cd regulations/scripts && python -m venv .venv && .venv/bin/pip install -r requirements.txt"
  exit 1
fi

echo "==> Ingesting 10 CFR Parts 50, 52, 100"
echo "    API: $API_URL"
echo "    Args: $*"
echo ""

"$PYTHON" "$INGEST_SCRIPT" --api-url "$API_URL" "$@"
