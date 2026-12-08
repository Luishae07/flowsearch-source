package main

// A block list of forum servers whose posts are never shown: bots that copy threads from other sites (Reddit mirrors and the like), spam servers.
// The list is the file forum-blocked-hosts.txt in the data folder, one server name a line (a server and all its subdomains). It is looked at again
// when the file changes (checked every 30 seconds), so a change needs no restart. The posts stay in the posts file; they are left out when results
// are made: the Forums tab, the forum search of the API, the home page feed, the community finder.

import (
	"os"
	"strings"
	"sync"
	"time"
)

var (
	hbMu   sync.Mutex
	hbSet  map[string]bool
	hbAt   time.Time
	hbMod  time.Time
	hbFile = fsData + "/forum-blocked-hosts.txt"
)

func forumBlocked(host string) bool {
	hbMu.Lock()
	defer hbMu.Unlock()
	if time.Since(hbAt) > 30*time.Second {
		hbAt = time.Now()
		if st, err := os.Stat(hbFile); err == nil && !st.ModTime().Equal(hbMod) {
			m := map[string]bool{}
			if b, err := os.ReadFile(hbFile); err == nil {
				for _, l := range strings.Fields(strings.ToLower(string(b))) {
					if !strings.HasPrefix(l, "#") {
						m[strings.TrimPrefix(l, "www.")] = true
					}
				}
			}
			hbSet, hbMod = m, st.ModTime()
		}
	}
	h := strings.TrimPrefix(strings.ToLower(host), "www.")
	for h != "" {
		if hbSet[h] {
			return true
		}
		i := strings.IndexByte(h, '.')
		if i < 0 {
			break
		}
		h = h[i+1:]
	}
	return false
}
