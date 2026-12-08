package main

// Finding repositories. GitHub's search shows at most 1,000 results for one query, so the search is cut into small windows: repositories with a
// range of stars, created in a range of days. A window with more than 1,000 results is cut in two halves, again and again, until each piece fits
// (or is a single day). The windows are done from the most-starred repositories down to -min-stars; a finished window is written to
// windows-done.txt, so a stopped crawl does not start again at the beginning.

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

var starBrackets = [][2]int{{1000, 0}, {300, 999}, {100, 299}, {50, 99}, {25, 49}, {10, 24}, {5, 9}, {1, 4}}

func searchPage(q string, page int) (int, []repo, error) {
	url := fmt.Sprintf("https://api.github.com/search/repositories?q=%s&sort=stars&order=desc&per_page=100&page=%d", escape(q), page)
	resp, err := ghGet(url)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	var r struct {
		Total int `json:"total_count"`
		Items []struct {
			FullName string `json:"full_name"`
			Stars    int    `json:"stargazers_count"`
			Lang     string `json:"language"`
			Branch   string `json:"default_branch"`
			Size     int    `json:"size"`
			Pushed   string `json:"pushed_at"`
			Desc     string `json:"description"`
			Fork     bool   `json:"fork"`
			Licence  struct {
				SPDX string `json:"spdx_id"`
			} `json:"license"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return 0, nil, err
	}
	var out []repo
	for _, it := range r.Items {
		if it.Fork || it.Licence.SPDX != "MIT" || it.Size > 300000 {
			continue
		}
		out = append(out, repo{Name: it.FullName, Stars: it.Stars, Lang: it.Lang, Branch: it.Branch, SizeKB: it.Size, Pushed: it.Pushed, Desc: it.Desc})
	}
	time.Sleep(2500 * time.Millisecond) // the search API allows 30 requests a minute
	return r.Total, out, nil
}

func escape(s string) string {
	r := ""
	for _, c := range []byte(s) {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
			r += string(c)
		case c == ' ':
			r += "+"
		default:
			r += fmt.Sprintf("%%%02X", c)
		}
	}
	return r
}

func enumerate(out string, minStars int, done map[string]bool, jobs chan<- repo, stop func() bool) {
	winDone := readSet(out + "/windows-done.txt")
	wf, _ := os.OpenFile(out+"/windows-done.txt", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	const day = 24 * time.Hour
	start := time.Date(2007, 10, 1, 0, 0, 0, 0, time.UTC)
	end := time.Now().UTC()
	var sweep func(lo, hi int, from, to time.Time) bool
	sweep = func(lo, hi int, from, to time.Time) bool {
		if stop() {
			return false
		}
		key := fmt.Sprintf("%d-%d_%s_%s", lo, hi, from.Format("2006-01-02"), to.Format("2006-01-02"))
		if winDone[key] {
			return true
		}
		stars := fmt.Sprintf("stars:>=%d", lo)
		if hi > 0 {
			stars = fmt.Sprintf("stars:%d..%d", lo, hi)
		}
		q := fmt.Sprintf("license:mit fork:false %s created:%s..%s", stars, from.Format("2006-01-02"), to.Format("2006-01-02"))
		total, items, err := searchPage(q, 1)
		if err != nil {
			log.Printf("search: %v", err)
			time.Sleep(30 * time.Second)
			return true
		}
		if total == 0 {
			wf.WriteString(key + "\n")
			return true
		}
		if total > 1000 && to.Sub(from) >= 2*day {
			mid := from.Add((to.Sub(from) / 2).Truncate(day))
			if !sweep(lo, hi, from, mid) || !sweep(lo, hi, mid.Add(day), to) {
				return false
			}
			wf.WriteString(key + "\n")
			return true
		}
		log.Printf("window %s: %d repositories", key, total)
		pages := (min(total, 1000) + 99) / 100
		for p := 1; p <= pages; p++ {
			if p > 1 {
				var err error
				_, items, err = searchPage(q, p)
				if err != nil {
					break
				}
			}
			for _, rp := range items {
				if done[rp.Name] {
					continue
				}
				if stop() {
					return false
				}
				jobs <- rp
				done[rp.Name] = true
			}
		}
		wf.WriteString(key + "\n")
		return true
	}
	for _, br := range starBrackets {
		if br[0] < minStars {
			break
		}
		log.Printf("stars %d..%d: starting", br[0], br[1])
		if !sweep(br[0], br[1], start, end) {
			log.Printf("stopping: the disk budget is used")
			return
		}
	}
	log.Printf("all search windows are done")
}
