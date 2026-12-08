#!/bin/sh
# Asks the Overpass API for every fuel station in Germany (OpenStreetMap, ODbL) and saves the answer. Tries again when the server says it is busy.
# usage: nohup sh overpass.sh > data/overpass.log 2>&1 &     (the log ends with GOT-IT or GAVE-UP)
cd "$(dirname "$0")/data" || exit 1
for i in 1 2 3 4 5 6; do
  for url in https://api.overpass-turbo.eu/interpreter https://overpass.private.coffee/api/interpreterhttps://overpass.kumi.systems/api/interpreter https://overpass-api.de/api/interpreter https://maps.mail.ru/osm/tools/overpass/api/interpreter; do
    curl -s -m 200 -A "flowsearch-charge (open source search engine)" \
      --data-urlencode 'data=[out:json][timeout:180];area["ISO3166-1"="DE"][admin_level=2]->.a;nwr["amenity"="fuel"](area.a);out center tags;' \
      -o fuel.overpass.json -w "round $i, $url: HTTP %{http_code} %{size_download} bytes\n" "$url"
    if head -c 300 fuel.overpass.json | grep -q '"elements"'; then echo "GOT-IT from $url"; exit 0; fi
  done
  sleep 20
done
echo GAVE-UP
