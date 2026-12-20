#!/bin/sh
# Makes the screenshot browser's own network (namespace "darkshot"): its only way out is the Proton VPN WireGuard tunnel
# in /srv/secrets/proton_wg.conf. The rest of this machine keeps its normal connection. If the tunnel is down, nothing
# gets out: there is no other route. Remove it with: ip netns del darkshot
set -e
ns=darkshot
conf=/srv/secrets/proton_wg.conf
# "vpn.sh de": a second network with a Swiss exit, for the screenshots of the German pages
if [ "$1" = de ]; then ns=darkshot_ch; conf=/srv/secrets/proton_wg_ch.conf; fi
# "vpn.sh grade-eu": an exit inside the EU (the Netherlands), for the privacy grade as a visitor from the EU gets it
if [ "$1" = grade-eu ]; then ns=darkshot_eu; conf=/srv/secrets/proton_wg_eu.conf; fi
# "vpn.sh grade-jp": an exit in Japan, for the privacy grade as a visitor from there gets it
if [ "$1" = grade-jp ]; then ns=darkshot_jp; conf=/srv/secrets/proton_wg_jp.conf; fi
# While the US server is down, screenshots (no argument) go out through the Dutch exit: delete the file to go back,
# then "ip -n darkshot link del wgshot" and start flowsearch-darkshot-grade again.
if [ -z "$1" ] && [ -e /srv/secrets/us_exit_down ]; then conf=/srv/secrets/proton_wg_eu.conf; fi
# only one country at a time (one Proton connection): the other tunnels come down first. Callers take turns with the
# lock /run/flowsearch-vpn.lock.
for other in darkshot darkshot_ch darkshot_eu darkshot_jp; do
  [ $other = $ns ] || ip -n $other link del wgshot >/dev/null 2>&1 || true
done
carries() { ip netns exec $ns curl -sf -o /dev/null -m 4 --resolve www.cloudflare.com:443:104.16.123.96 https://www.cloudflare.com/cdn-cgi/trace; }
# a tunnel that is up stays, but only if traffic gets through it: one that went dead is taken down and made again
if ip -n $ns link show wgshot >/dev/null 2>&1; then
  { carries || carries; } && exit 0
  ip -n $ns link del wgshot
fi
ip netns list | grep -q "^$ns\b" || ip netns add $ns
ip -n $ns link set lo up
ip link del wgshot 2>/dev/null || true
ip link add wgshot type wireguard
ip link set wgshot netns $ns # the encrypted packets still leave through the normal network, where the interface was made
grep -v -E '^(Address|DNS)' "$conf" | ip netns exec $ns wg setconf wgshot /dev/stdin
ip -n $ns addr add "$(sed -n 's/^Address *= *\([0-9./]*\).*/\1/p' "$conf")" dev wgshot
ip -n $ns link set wgshot up
ip -n $ns route add default dev wgshot
# a fresh tunnel needs a moment: wait (at most 6 seconds) until the other side has answered
for i in $(seq 30); do
  t=$(ip netns exec $ns wg show wgshot latest-handshakes | awk '{print $2}')
  [ "${t:-0}" != 0 ] && break
  sleep 0.2
done
# right after a change of country Proton cuts off secure connections for a few seconds: wait until one gets through
# (at most about a minute), or the first pages of the batch would fail
for i in $(seq 20); do
  ip netns exec $ns curl -sf -o /dev/null -m 2 --resolve www.cloudflare.com:443:104.16.123.96 https://www.cloudflare.com/cdn-cgi/trace && break
  sleep 1
done
