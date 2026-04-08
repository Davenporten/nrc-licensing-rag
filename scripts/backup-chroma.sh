#!/usr/bin/env bash
# Back up the ChromaDB volume to a local tar archive.
#
# Usage:
#   ./scripts/backup-chroma.sh                        # saves to ./backups/chroma_YYYYMMDD_HHMMSS.tar.gz
#   ./scripts/backup-chroma.sh --output /path/to/dir  # custom output directory
#
# Restore:
#   docker compose stop chromadb
#   docker run --rm \
#     -v smc_chroma_data:/data \
#     -v /path/to/backups:/backup \
#     alpine sh -c "cd / && tar xzf /backup/chroma_YYYYMMDD_HHMMSS.tar.gz"
#   docker compose up -d chromadb

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
OUTPUT_DIR="$REPO_ROOT/backups"
TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
ARCHIVE_NAME="chroma_${TIMESTAMP}.tar.gz"

# Parse --output flag
while [[ $# -gt 0 ]]; do
  case "$1" in
    --output) OUTPUT_DIR="$2"; shift 2 ;;
    *) echo "Unknown argument: $1"; exit 1 ;;
  esac
done

mkdir -p "$OUTPUT_DIR"
ARCHIVE_PATH="$OUTPUT_DIR/$ARCHIVE_NAME"

echo "==> Backing up ChromaDB volume to $ARCHIVE_PATH"

# Check volume exists
if ! docker volume inspect smc_chroma_data &>/dev/null; then
  echo "ERROR: Docker volume smc_chroma_data not found"
  exit 1
fi

docker run --rm \
  -v smc_chroma_data:/data \
  -v "$OUTPUT_DIR":/backup \
  alpine tar czf "/backup/$ARCHIVE_NAME" /data

SIZE=$(du -sh "$ARCHIVE_PATH" | cut -f1)
echo "==> Done: $ARCHIVE_PATH ($SIZE)"
echo ""
echo "To restore:"
echo "  docker compose stop chromadb"
echo "  docker run --rm -v smc_chroma_data:/data -v $OUTPUT_DIR:/backup alpine sh -c 'cd / && tar xzf /backup/$ARCHIVE_NAME'"
echo "  docker compose up -d chromadb"
