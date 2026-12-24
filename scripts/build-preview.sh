#!/usr/bin/env bash
# A preview build: same code, drawings shrunk, only for sending through a chat
# that caps attachments. Never the delivery; the release asset is the delivery.
set -euo pipefail
cd "$(dirname "$0")/.."

VER="$(tr -d '[:space:]' < VERSION)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

cp -r . "$TMP/crave"
cd "$TMP/crave"
python3 - <<'PY'
from PIL import Image
import glob, os
for f in glob.glob('internal/ui/img/*.png'):
    im = Image.open(f).convert('RGB')
    w, h = im.size
    if w > 1024:
        im = im.resize((1024, round(h * 1024 / w)), Image.LANCZOS)
    im.quantize(colors=256).save(f, 'PNG', optimize=True)
PY
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" \
  -o "dist/CRAVE-$VER-preview.exe" ./cmd/crave
cp "dist/CRAVE-$VER-preview.exe" "$OLDPWD/dist/" 2>/dev/null || true
echo "preview: dist/CRAVE-$VER-preview.exe"
