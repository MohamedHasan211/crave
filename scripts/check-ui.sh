#!/usr/bin/env bash
# Build, then walk every screen in a real browser and look at the text.
set -euo pipefail
cd "$(dirname "$0")/.."
go build -trimpath -o dist/crave-linux-amd64 ./cmd/crave
node scripts/screens.js
