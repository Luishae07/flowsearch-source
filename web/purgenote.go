package main

// Pages are kept for an hour in front of us. When a site gets a new screenshot or privacy grade, a note is left here and
// cmd/cfpurge (which has the key; this server does not) drops the site's pages from that cache.

import (
	"os"
	"strings"
)

func purgeSoon(site string) {
	if site == "" || len(site) > 200 || strings.ContainsAny(site, "/\\?# ") || strings.HasPrefix(site, ".") {
		return
	}
	dir := fsData + "/purge"
	os.MkdirAll(dir, 0o755)
	os.WriteFile(dir+"/"+site, nil, 0o644)
}
