#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
go run ./scripts/readme-demo/main.go "$tmp/demo.html"
chrome="${CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
"$chrome" --headless --disable-gpu --no-first-run --disable-background-networking --user-data-dir="$tmp/chrome" --window-size=1280,900 --screenshot="$tmp/report.png" "file://$tmp/demo.html"
mkdir -p docs/assets
cp "$tmp/report.png" docs/assets/readme-regression-report.png
