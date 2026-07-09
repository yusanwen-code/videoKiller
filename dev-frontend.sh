#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"

echo "=== Starting Video Deduper frontend dev server ==="
echo "Open http://localhost:34115 in your browser."
echo "Note: Wails Go API bindings are not available in browser dev mode."
cd "$PROJECT_ROOT/frontend"
npm run dev
