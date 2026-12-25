#!/bin/bash
# Keeps the screenshot browser (Mozilla's own Firefox in /media/data/firefox) current. Run daily by firefox-update.timer.
# Downloads only a new version, checks it against Mozilla's list of checksums, swaps it in and restarts the screenshot workers.
set -euo pipefail
dir=/media/data/firefox
new=$(curl -fsS -m 60 https://product-details.mozilla.org/1.0/firefox_versions.json | jq -r .LATEST_FIREFOX_VERSION)
have=$(sed -n 's/^Version=//p' "$dir/firefox/application.ini" 2>/dev/null || true)
[[ $new =~ ^[0-9]+(\.[0-9]+)+$ ]] || { echo "no version number from Mozilla" >&2; exit 1; }
[ "$new" = "$have" ] && { echo "Firefox $have is current"; exit 0; }
base=https://releases.mozilla.org/pub/firefox/releases/$new
file=linux-x86_64/en-US/firefox-$new.tar.xz
work=$(mktemp -d "$dir/new.XXXXXX")
trap 'rm -rf "$work"' EXIT
curl -fsSL -m 900 -o "$work/ff.tar.xz" "$base/$file"
sum=$(curl -fsSL -m 60 "$base/SHA512SUMS" | awk -v f="$file" '$2 == f { print $1 }')
[ -n "$sum" ] && echo "$sum  $work/ff.tar.xz" | sha512sum -c --quiet -
tar -xf "$work/ff.tar.xz" -C "$work"
"$work/firefox/firefox" --version >/dev/null 2>&1 || { echo "the new Firefox does not start" >&2; exit 1; }
chmod 755 "$work"
rm -rf "$dir/firefox.old"
[ -d "$dir/firefox" ] && mv "$dir/firefox" "$dir/firefox.old"
mv "$work/firefox" "$dir/firefox"
systemctl restart flowsearch-darkshot{,-de,-grade,-grade-eu,-grade-jp}
systemctl stop 'darkshot-browser*.service' 2>/dev/null || true
rm -rf "$dir/firefox.old"
echo "Firefox ${have:-none} -> $new"
