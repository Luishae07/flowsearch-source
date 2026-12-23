package main

// Some kinds of page are seldom what a searcher wants: a wiki's own administration pages, page 26 of a list, a bare database
// entry, one post of a forum. pageKind gives the factor their score is multiplied by (1 = an ordinary page). It is used twice:
// for the first order (searchMain) and again after Jev has judged the results (jevReorder), so Jev's order keeps it.

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	wikiAdminRe = regexp.MustCompile(`^/wiki/(Wikipedia|Talk|User|User_talk|Template|Category|Help|Portal|File|Special|Draft|Module|MediaWiki)(_talk)?:`)
	pagingRe    = regexp.MustCompile(`(?i)(^|&)(page|p|offset|start|sort|order|ccm_paging_p[^=]*|ccm_order_by[^=]*)=`)
	forumPostRe = regexp.MustCompile(`^/(post|comment)/\d+`)
)

func pageKind(query, rawURL string) float64 {
	u, err := url.Parse(rawURL)
	if err != nil {
		return 1
	}
	q, host := strings.ToLower(query), strings.ToLower(u.Hostname())
	if strings.Contains(q, "site:") { // browsing one site: nothing is pushed down
		return 1
	}
	asked := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(q, w) {
				return true
			}
		}
		return false
	}
	f := 1.0
	if m := wikiAdminRe.FindStringSubmatch(u.Path); m != nil && !asked(strings.ToLower(m[1])+":") {
		f *= 0.4
	}
	if pagingRe.MatchString(u.RawQuery) {
		f *= 0.6
	}
	if strings.HasSuffix(host, "wikidata.org") && !asked("wikidata") {
		f *= 0.5
	}
	if forumPostRe.MatchString(u.Path) && !asked("lemmy", "reddit", "forum", "post") {
		f *= 0.7
	}
	return f
}
