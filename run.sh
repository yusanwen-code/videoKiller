#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"

echo "=== Starting Video Deduper (production binary) ==="
"$PROJECT_ROOT/bin/video-deduper"
