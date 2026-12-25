#!/bin/bash
# Keeps cjxl and djxl (and jpegli's tools when the release has them) at the newest release of libjxl, as the ready-made static
# Linux build. They go to /usr/local/bin, which comes before Debian's copies. Run daily by firefox-update.service.
set -euo pipefail
have=$(/usr/local/bin/cjxl --version 2>/dev/null | sed -n 's/^cjxl v\([0-9.]*\).*/\1/p' || true)
info=$(curl -fsS -m 60 https://api.github.com/repos/libjxl/libjxl/releases/latest)
new=$(jq -r '.tag_name | ltrimstr("v")' <<<"$info")
[[ $new =~ ^[0-9]+(\.[0-9]+)+$ ]] || { echo "no version number from GitHub" >&2; exit 1; }
[ "$new" = "$have" ] && { echo "cjxl $have is current"; exit 0; }
asset=jxl-linux-x86_64-static.tar.lz
url=$(jq -r --arg n "$asset" '.assets[] | select(.name == $n) | .browser_download_url' <<<"$info")
sum=$(jq -r --arg n "$asset" '.assets[] | select(.name == $n) | .digest | ltrimstr("sha256:")' <<<"$info")
mkdir -p /media/data/libjxl
work=$(mktemp -d /media/data/libjxl/new.XXXXXX)
trap 'rm -rf "$work"' EXIT
curl -fsSL -m 600 -o "$work/$asset" "$url"
echo "$sum  $work/$asset" | sha256sum -c --quiet -
tar --lzip -xf "$work/$asset" -C "$work"
# both must start and give a picture back before anything is replaced
cj=$(find "$work" -type f -name cjxl | head -1)
dj=$(find "$work" -type f -name djxl | head -1)
chmod +x "$cj" "$dj"
printf 'P6\n1 1\n255\nabc' | "$cj" - - --quiet | "$dj" - - --output_format ppm --quiet >/dev/null
for tool in cjxl djxl cjpegli djpegli; do
  f=$(find "$work" -type f -name "$tool" | head -1)
  [ -n "$f" ] && install -m 755 "$f" /usr/local/bin/"$tool"
done
echo "cjxl ${have:-from Debian} -> $new"
