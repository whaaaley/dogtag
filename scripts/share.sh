#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Draws the pictures a link to the website shows, site/og-home.png and site/og-dogtag.png, from site/share.html and the logo.
# It needs Chromium or Chrome. Run it again when either of them changes.
browser=$(command -v chromium || command -v chromium-browser || command -v google-chrome) || { echo "share.sh needs Chromium or Chrome" >&2; exit 1; }
profile=$(mktemp -d)
trap 'rm -rf "$profile"' EXIT
for page in home dogtag; do
  "$browser" --headless=new --disable-gpu --hide-scrollbars --allow-file-access-from-files --user-data-dir="$profile" --window-size=1200,630 \
    --virtual-time-budget=2000 --screenshot="site/og-$page.png" "file://$PWD/site/share.html#$page" 2>/dev/null
done
