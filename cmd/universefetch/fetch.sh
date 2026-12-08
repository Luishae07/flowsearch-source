#!/bin/sh
# Downloads the stars within about 326 light-years (parallax over 10 mas, measured well) from ESA's Gaia archive (open data, https://www.cosmos.esa.int/gaia).
# The archive's quick service cuts every answer at 50,000 rows, so the sky is fetched in 36 slices of 10 degrees of right ascension.
# usage: nohup sh fetch.sh > data/fetch.log 2>&1 &      (the log ends with DONE or FAILED)
cd "$(dirname "$0")/data" || exit 1
rm -f gaia-near.csv gaia-slice-*.csv
a=0
while [ "$a" -lt 360 ]; do
  b=$((a + 10))
  f="gaia-slice-$(printf %03d "$a").csv"
  curl -s -m 150 -A "flowsearch-universe (open source search engine)" "https://gea.esac.esa.int/tap-server/tap/sync" \
    --data-urlencode "REQUEST=doQuery" --data-urlencode "LANG=ADQL" --data-urlencode "FORMAT=csv" \
    --data-urlencode "QUERY=SELECT source_id, ra, dec, parallax, phot_g_mean_mag, bp_rp FROM gaiadr3.gaia_source WHERE parallax > 10 AND parallax_over_error > 10 AND ra >= $a AND ra < $b" -o "$f"
  n=$(($(wc -l < "$f") - 1))
  echo "ra $a-$b: $n stars"
  if [ "$n" -ge 50000 ] || [ "$n" -lt 100 ]; then echo "FAILED (the slice has $n rows: cut off or empty)"; exit 1; fi
  a=$b
done
echo DONE
