#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"

echo "=== Building Video Deduper ==="

cd "$PROJECT_ROOT/frontend"
echo "[1/3] Installing frontend dependencies..."
npm install

echo "[2/3] Building frontend..."
npm run build

cd "$PROJECT_ROOT"
echo "[3/3] Building Go binary..."
go build -o "$PROJECT_ROOT/bin/video-deduper" ./cmd/deduper

echo "=== Build complete: $PROJECT_ROOT/bin/video-deduper ==="
