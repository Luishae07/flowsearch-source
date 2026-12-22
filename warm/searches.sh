#!/bin/sh
# Puts the searches of warm-searches.txt into Cloudflare's cache (the rule keeps them 5 days). Run by flowsearch-warm.timer.
ok=0
all=0
while read -r q; do
	[ -n "$q" ] || continue
	all=$((all + 1))
	code=$(curl -sS -m 60 -o /dev/null -w '%{http_code}' -A 'FlowsearchWarmer/1.0 (+https://flowsearch.org/bots)' \
		-H @/srv/secrets/warm_header -H 'Accept: text/html' -H 'Accept-Language: en-US,en' -H 'Accept-Encoding: gzip' \
		--get --data-urlencode "q=$q" https://flowsearch.org/search)
	[ "$code" = 200 ] && ok=$((ok + 1))
done </media/data/mysearch/warm-searches.txt
printf 'warmed %s of %s searches\n' "$ok" "$all"
