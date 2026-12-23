#!/bin/sh
# Makes the screenshot browser's own network (namespace "darkshot"): its only way out is the Proton VPN WireGuard tunnel
# in /srv/secrets/proton_wg.conf. The rest of this machine keeps its normal connection. If the tunnel is down, nothing
# gets out: there is no other route. Remove it with: ip netns del darkshot
#
# A server can die while still answering the handshake. So a tunnel counts only when a page gets through it. If none does,
# the spare files of the same country (the same name plus an ending: proton_wg.conf.us120) are tried, and the one that works
# becomes the main file. If no US server works, the PICTURES (not the privacy grades, which must be true to their country)
# go out through the Dutch exit until a US one works again. Exit 1 when nothing carries traffic.
set -e
ns=darkshot
conf=/srv/secrets/proton_wg.conf
# "vpn.sh de": a second network with a Swiss exit, for the screenshots of the German pages
if [ "$1" = de ]; then ns=darkshot_ch; conf=/srv/secrets/proton_wg_ch.conf; fi
# "vpn.sh grade-eu": an exit inside the EU (the Netherlands), for the privacy grade as a visitor from the EU gets it
if [ "$1" = grade-eu ]; then ns=darkshot_eu; conf=/srv/secrets/proton_wg_eu.conf; fi
# "vpn.sh grade-jp": an exit in Japan, for the privacy grade as a visitor from there gets it
if [ "$1" = grade-jp ]; then ns=darkshot_jp; conf=/srv/secrets/proton_wg_jp.conf; fi
# By hand: while this file is there, screenshots (no argument) go out through the Dutch exit.
if [ -z "$1" ] && [ -e /srv/secrets/us_exit_down ]; then conf=/srv/secrets/proton_wg_eu.conf; fi
fallback=/run/flowsearch-vpn.dutch-pictures # says that the tunnel in "darkshot" is the Dutch stand-in
# only one country at a time (one Proton connection): the other tunnels come down first. Callers take turns with the
# lock /run/flowsearch-vpn.lock.
for other in darkshot darkshot_ch darkshot_eu darkshot_jp; do
  [ $other = $ns ] || ip -n $other link del wgshot >/dev/null 2>&1 || true
done
# the Dutch stand-in is never used for anything but pictures
if [ $ns = darkshot ] && [ -e $fallback ]; then ip -n $ns link del wgshot >/dev/null 2>&1 || true; rm -f $fallback; fi
carries() { ip netns exec $ns curl -sf -o /dev/null -m ${1:-4} --resolve www.cloudflare.com:443:104.16.123.96 https://www.cloudflare.com/cdn-cgi/trace; }
# a tunnel that is up stays, but only if traffic gets through it: one that went dead is taken down and made again
if ip -n $ns link show wgshot >/dev/null 2>&1; then
  { carries || carries; } && exit 0
  ip -n $ns link del wgshot
fi
ip netns list | grep -q "^$ns\b" || ip netns add $ns
ip -n $ns link set lo up

# up FILE: makes the tunnel of one server file; true when a page gets through it
up() {
  ip -n $ns link del wgshot >/dev/null 2>&1 || true
  ip link del wgshot 2>/dev/null || true
  ip link add wgshot type wireguard
  ip link set wgshot netns $ns # the encrypted packets still leave through the normal network, where the interface was made
  grep -v -E '^(Address|DNS)' "$1" | ip netns exec $ns wg setconf wgshot /dev/stdin || return 1
  ip -n $ns addr add "$(sed -n 's/^Address *= *\([0-9./]*\).*/\1/p' "$1")" dev wgshot
  ip -n $ns link set wgshot up
  ip -n $ns route add default dev wgshot
  # a fresh tunnel needs a moment: wait (at most 6 seconds) until the other side has answered
  for i in $(seq 30); do
    t=$(ip netns exec $ns wg show wgshot latest-handshakes | awk '{print $2}')
    [ "${t:-0}" != 0 ] && break
    sleep 0.2
  done
  # right after a change of country Proton cuts off secure connections for a few seconds: wait until one gets through
  # (at most about 45 seconds)
  for i in $(seq 15); do
    carries 2 && return 0
    sleep 1
  done
  return 1
}

# when every server of a country has just failed, they are not tried again for 30 minutes (each try costs most of a minute)
dead=/run/flowsearch-vpn.dead-$(basename "$conf")
recently_dead() { [ -n "$(find "$dead" -mmin -30 2>/dev/null)" ]; }
if ! recently_dead; then
  up "$conf" && { rm -f "$dead"; exit 0; }
  echo "vpn.sh: $(basename "$conf") carries no traffic, trying the spares" >&2
fi
for spare in "$conf".*; do
  recently_dead && break
  [ -e "$spare" ] || continue
  case "$spare" in *.old) continue ;; esac
  cmp -s "$spare" "$conf" && continue
  if up "$spare"; then
    cp -p "$spare" "$conf"
    rm -f "$dead"
    echo "vpn.sh: switched to $(basename "$spare")" >&2
    exit 0
  fi
done
recently_dead || : > "$dead"
if [ -z "$1" ] && up /srv/secrets/proton_wg_eu.conf; then
  : > $fallback
  echo "vpn.sh: no US server works, pictures go through the Dutch exit" >&2
  exit 0
fi
ip -n $ns link del wgshot >/dev/null 2>&1 || true
echo "vpn.sh: no server carries traffic for $ns" >&2
exit 1
