package main

// Host boosts for the ranking: pages of some sites are multiplied by a factor, so they come higher in the results.
// Built in: Wikipedia articles (every language, only the /wiki/<article> pages, not talk, user, file or special pages).
// More can be added without a rebuild in the file /media/data/mysearch/rank-boost.txt, one line per site:
//
//	example.org 1.5        every page of example.org and its subdomains, scores times 1.5
//	# a line starting with # is a comment
//
// A factor of 1 (or less) does nothing. The file is read again whenever it changes (looked at most every 5 seconds).
// Remove the built-in Wikipedia boost by setting its factor to 1: write the line `wikipedia.org 1`.

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const wikipediaBoost = 1.8

var (
	boostMu   sync.RWMutex
	boostAt   time.Time
	boostMod  time.Time
	boostList = map[string]float64{}
	boostFile = fsData + "/rank-boost.txt"
)

func loadBoosts() {
	boostMu.RLock()
	fresh := time.Since(boostAt) < 5*time.Second
	boostMu.RUnlock()
	if fresh {
		return
	}
	boostMu.Lock()
	defer boostMu.Unlock()
	boostAt = time.Now()
	st, err := os.Stat(boostFile)
	if err != nil {
		boostList, boostMod = map[string]float64{}, time.Time{}
		return
	}
	if st.ModTime().Equal(boostMod) {
		return
	}
	f, err := os.Open(boostFile)
	if err != nil {
		return
	}
	defer f.Close()
	m := map[string]float64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(strings.SplitN(sc.Text(), "#", 2)[0])
		if len(fs) != 2 {
			continue
		}
		if v, err := strconv.ParseFloat(fs[1], 64); err == nil && v > 0 && v <= 10 {
			m[strings.ToLower(strings.TrimPrefix(fs[0], "www."))] = v
		}
	}
	boostList, boostMod = m, st.ModTime()
}

// isWikipediaArticle: a Wikipedia page that is an article (not Talk:, User:, File:, Special:, Category: and so on).
func isWikipediaArticle(host, path string) bool {
	if host != "wikipedia.org" && !strings.HasSuffix(host, ".wikipedia.org") {
		return false
	}
	name, ok := strings.CutPrefix(path, "/wiki/")
	return ok && name != "" && !strings.Contains(name, ":") && name != "Main_Page" && !strings.HasPrefix(name, "Special")
}

// hostBoost: the factor the score of a page of this host and path is multiplied by (1 = no change).
func hostBoost(host, path string) float64 {
	loadBoosts()
	host = strings.ToLower(strings.TrimPrefix(host, "www."))
	boostMu.RLock()
	defer boostMu.RUnlock()
	// the most specific entry in the file that matches (a.b.org before b.org before org)
	for h := host; h != ""; {
		if v, ok := boostList[h]; ok {
			if h == "wikipedia.org" && !isWikipediaArticle(host, path) {
				return 1
			}
			return v
		}
		i := strings.Index(h, ".")
		if i < 0 {
			break
		}
		h = h[i+1:]
	}
	if isWikipediaArticle(host, path) {
		return wikipediaBoost
	}
	return 1
}
