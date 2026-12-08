#!/usr/bin/env python3
# Reads the gas stations of one area out of Overture Maps (open data, https://overturemaps.org, "places" theme) and writes them as GeoJSON lines
# for chargefetch (-fuel). Only the part of the data inside the box is read from the public storage (no key, no full download).
#
#   /home/me/venv/bin/python -I places.py <release> <west> <south> <east> <north> <out.geojsonseq>
#   e.g.  places.py 2026-10-21.0 5.8 47.2 15.1 55.1 data/fuel.geojsonseq
import json
import sys

import duckdb

release, out = sys.argv[1], sys.argv[6]
west, south, east, north = map(float, sys.argv[2:6])
con = duckdb.connect()
con.execute("SET threads=2")                       # be gentle: this machine also runs the search
con.execute("INSTALL httpfs; LOAD httpfs; SET s3_region='us-west-2';")
src = "s3://overturemaps-us-west-2/release/%s/theme=places/type=place/*" % release
rows = con.execute("""
  SELECT names.primary AS name, brand.names.primary AS brand, bbox.xmin AS x, bbox.ymin AS y, operating_status AS status, confidence
  FROM read_parquet(?, hive_partitioning=1)
  WHERE bbox.xmin BETWEEN ? AND ? AND bbox.ymin BETWEEN ? AND ?
    AND (basic_category = 'gas_station' OR taxonomy.primary = 'gas_station' OR list_contains(taxonomy.hierarchy, 'gas_station'))
""", [src, west, east, south, north]).fetchall()
n = 0
with open(out, "w") as f:
    for name, brand, x, y, status, conf in rows:
        if status is not None and status != "open":
            continue
        if conf is not None and conf < 0.4:
            continue
        props = {"amenity": "fuel"}
        if name:
            props["name"] = name
        if brand:
            props["brand"] = brand
        f.write(json.dumps({"type": "Feature", "properties": props, "geometry": {"type": "Point", "coordinates": [round(x, 5), round(y, 5)]}}, ensure_ascii=False) + "\n")
        n += 1
print("wrote %s: %d gas stations (of %d in the box)" % (out, n, len(rows)))
