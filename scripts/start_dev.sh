#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if ! command -v go >/dev/null 2>&1; then
  echo "[CashewBlog] Error: Go is not installed or not in PATH." >&2
  exit 1
fi

if ! command -v node >/dev/null 2>&1; then
  echo "[CashewBlog] Error: Node.js is not installed or not in PATH." >&2
  exit 1
fi

if [ ! -f "web/node_modules/vite/package.json" ]; then
  echo "[CashewBlog] Installing frontend dependencies in web/..."
  npx --yes pnpm@10.18.0 --dir web install
fi

exec node tools/dev.mjs "$@"
