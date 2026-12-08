package main

// Privacy grades measured on Scrapy Cloud: sites waiting for a grade are collected and sent together as one job of the
// spider "grade". It reads each front page's code (no browser) and reports which hosts the page names for its scripts,
// pictures, frames and style sheets to POST /api/trackjob; they are matched here against EasyList and EasyPrivacy.

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// (Grading jobs are no longer sent to Scrapy Cloud: see gradebrowser.go.)

// trFromCode grades a site from the hosts its front page's code names.
func trFromCode(site string, hosts []string) *trackRating {
	first := regDomain(site)
	ads, trk := map[string]bool{}, map[string]bool{}
	for _, h := range hosts {
		h = strings.ToLower(strings.TrimSpace(h))
		rd := regDomain(h)
		if rd == first || h == site || !strings.Contains(h, ".") {
			continue
		}
		switch {
		case inTrackList(trAd, h):
			ads[rd] = true
		case inTrackList(trTr, h):
			trk[rd] = true
		}
	}
	var names, others []string
	for rd := range ads {
		delete(trk, rd)
		names = append(names, rd)
	}
	for rd := range trk {
		others = append(others, rd)
	}
	sort.Strings(names)
	sort.Strings(others)
	names = append(names, others...)
	if len(names) > 12 {
		names = names[:12]
	}
	score := 3*minInt(len(ads), 10) + 2*minInt(len(trk), 10)
	return &trackRating{Site: site, Grade: trGrade(score), Score: score, Ads: len(ads), Track: len(trk), Names: names, Reqs: len(hosts), At: time.Now().Unix(), Method: "code"}
}

func apiTrackJob(w http.ResponseWriter, r *http.Request) {
	token, err := os.ReadFile(fsSecrets + "/mysearch_token")
	if err != nil || r.Method != http.MethodPost || !sameToken(r.Header.Get("Authorization"), strings.TrimSpace(string(token))) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var found []struct {
		Site  string   `json:"site"`
		Hosts []string `json:"hosts"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&found) != nil {
		http.Error(w, "bad report", http.StatusBadRequest)
		return
	}
	trLoad()
	saved := 0
	for _, f := range found {
		site := trackSite(f.Site)
		if site == "" {
			continue
		}
		rating := trFromCode(site, f.Hosts)
		grdMu.Lock()
		// a grade a real browser measured sees more: code alone never makes such a site look better
		if old := trRatings[site]; old != nil && old.Method != "code" && rating.Score <= old.Score {
			kept := *old
			kept.At = rating.At
			rating = &kept
		}
		trRatings[site] = rating
		grdMu.Unlock()
		if file, e := os.OpenFile(trackRatingsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); e == nil {
			b, _ := json.Marshal(rating)
			file.Write(append(b, '\n'))
			file.Close()
			saved++
		}
	}
	apiOut(w, r, 200, map[string]any{"ok": true, "saved": saved})
}

func sameToken(header, token string) bool {
	return token != "" && subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(header, "Bearer ")), []byte(token)) == 1
}

func init() { http.HandleFunc("/api/trackjob", apiTrackJob) }
