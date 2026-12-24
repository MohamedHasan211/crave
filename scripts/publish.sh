#!/usr/bin/env bash
# Publish to GitHub. Nothing here runs until the repository owner says so.
# usage: scripts/publish.sh <github-user> [repo-name]
set -euo pipefail
cd "$(dirname "$0")/.."
USER_NAME="${1:?usage: scripts/publish.sh <github-user> [repo-name]}"
REPO="${2:-crave}"
VER="$(tr -d '[:space:]' < VERSION)"

git remote remove origin 2>/dev/null || true
git remote add origin "git@github.com:$USER_NAME/$REPO.git"
git push -u origin main
git push origin "v$VER"
gh release create "v$VER" "dist/CRAVE.exe" "dist/crave-$VER-source.zip" \
  --title "CRAVE $VER" \
  --notes "First release. Windows build attached; source archive attached."
echo "https://github.com/$USER_NAME/$REPO"
