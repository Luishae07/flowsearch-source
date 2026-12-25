#!/bin/sh
# darkshot.sh https://example.org/ out.jxl(as root; the browser itself runs as a throwaway user without our files)
set -e
here=$(dirname "$(readlink -f "$0")")
place=
cage() { # cage <unit name> <longest life in seconds> <argument for darkshot.py> [format]
  ns=darkshot
  [ "$place" = de ] && ns=darkshot_ch
  [ "$place" = grade-eu ] && ns=darkshot_eu
  [ "$place" = grade-jp ] && ns=darkshot_jp
  # this connection's own addresses (looked up now, outside the VPN): a page that shows them gets no picture
  mine="$(curl -4 -s -m 10 https://ipinfo.io/ip || true) $(curl -6 -s -m 10 https://v6.ipinfo.io/ip 2>/dev/null || true)"
  # kept in a file only root can read: if the lookup fails next time, the last known addresses are used
  ipfile=/media/data/mysearch/darkshots/home-ip.txt
  case $mine in
    [0-9]*.*) (umask 077; echo "$mine" > $ipfile) ;;
    *) mine=$(cat $ipfile 2>/dev/null || true) ;;
  esac
  systemd-run --unit="$1" -E DARKSHOT_FORMAT="${4:-png}" -E DARKSHOT_PLACE="$place" -E DARKSHOT_MINE="$mine" --quiet --pipe --wait --collect \
    -p DynamicUser=yes -p RuntimeDirectory="$1" -E HOME="/run/$1" -E TMPDIR="/run/$1" \
    -p ProtectSystem=strict -p ProtectHome=yes -p PrivateTmp=yes -p PrivateDevices=yes -p NoNewPrivileges=yes \
    -p TemporaryFileSystem="/srv /media" -p BindReadOnlyPaths="$here /media/data/mysearch/darkshots/addons /media/data/mysearch/shot-optout-hosts.txt /media/data/firefox" \
    -p IPAddressDeny="10.0.0.0/8 172.16.0.0/12 192.168.0.0/16 169.254.0.0/16 100.64.0.0/10 fc00::/7 fe80::/10" \
    -p IPAddressAllow=10.2.0.1 \
    -p NetworkNamespacePath=/run/netns/$ns -p BindReadOnlyPaths="$here/resolv.vpn.conf:/etc/resolv.conf" \
    -p MemoryMax=3000M -p TasksMax=800 -p RuntimeMaxSec="$2" \
    "$here/shot" "$3"
}
if [ "$1" = --serve ]; then # the lasting browser of the queue worker (it keeps the politeness rules itself)
  place=$2 # "de": the browser for the German pages
  name=darkshot-browser${place:+-$place}
  "$here/vpn.sh" $place
  systemctl stop $name.service 2>/dev/null || true
  cage $name 3600 --serve
  exit
fi
# politeness: one screenshot at a time, and the same website at most once a minute
last=/media/data/mysearch/darkshots/last
mkdir -p "$last"
exec 9>"$last/.lock"
flock -n 9 || { echo "another screenshot is running" >&2; exit 1; }
host=$(printf %s "$1" | sed -E 's#^[a-z]+://##; s#[/?\#].*##; s#^www\.##' | tr -cd 'A-Za-z0-9.-' | tr A-Z a-z)
[ -n "$host" ] || { echo "no website in the address" >&2; exit 1; }
if [ -n "$(find "$last/$host" -mmin -1 2>/dev/null)" ]; then echo "$host was photographed less than a minute ago" >&2; exit 1; fi
touch "$last/$host"
"$here/vpn.sh" # the browser gets its own network, out through the VPN only; without it there is no screenshot
case "$2" in *.png) form=png ;; *) form=jxl ;; esac
cage "darkshot-one-$$" 90 "$1" "$form" > "$2.new"
mv "$2.new" "$2"
