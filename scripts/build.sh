#!/usr/bin/env bash
# Build the Windows release. Stamps VERSION into the binary, then builds the exe
# and a source archive. Run from the repository root.
set -euo pipefail
cd "$(dirname "$0")/.."

VER="$(tr -d '[:space:]' < VERSION)"
echo "building CRAVE $VER"

# The version the app shows comes from this one line.
python3 - "$VER" <<'PY'
import re, sys
ver = sys.argv[1]
p = 'internal/server/version.go'
s = open(p).read()
s = re.sub(r'const BuildVersion = "[^"]*"', 'const BuildVersion = "%s"' % ver, s)
open(p, 'w').write(s)
PY

mkdir -p dist
go vet ./...
go test ./...

GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" \
  -o "dist/CRAVE.exe" ./cmd/crave

go build -trimpath -o "dist/crave-linux-amd64" ./cmd/crave

git archive --format=zip --prefix="crave-$VER/" -o "dist/crave-$VER-source.zip" HEAD 2>/dev/null || true

echo
ls -la dist
echo "done: dist/CRAVE.exe ($(du -h dist/CRAVE.exe | cut -f1))"
