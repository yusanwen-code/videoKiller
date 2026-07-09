#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"

echo "=== Starting Video Deduper backend only ==="
echo "This runs the Wails app with embedded frontend assets."
echo "Make sure you have built the frontend first: ./build.sh"
cd "$PROJECT_ROOT"
go run ./cmd/deduper
