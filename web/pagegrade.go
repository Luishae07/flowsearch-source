package main

// Privacy grades for single pages: a page that shows up in a search gets its own grade, measured right away from the
// US, the EU and Japan. Until it has one, its result shows the website's grade (trackrate.go).

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	pageBatch   = 14   // pages side by side in the one browser
	pagesPerDay = 3000 // at most
)

var (
	pageRatingsFile = fsData + "/page-ratings.jsonl"
	pageGradeMu     sync.RWMutex
	pageGrades      = map[string]*trackRating{} // by address
	pageTried       = map[string]time.Time{}
	pageWaiting     = make(chan string, 500)
	pageGradeOnce   sync.Once
)

func pageLoad() {
	pageGradeOnce.Do(func() {
		if f, err := os.Open(pageRatingsFile); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 4<<20)
			for sc.Scan() {
				var r trackRating
				if json.Unmarshal(sc.Bytes(), &r) == nil && r.Site != "" {
					rr := r
					pageGrades[r.Site] = &rr // the last line of a page wins
				}
			}
			f.Close()
		}
		go pageGrader()
	})
}

// queuePage puts a page in line unless it has a fresh grade or was tried lately. It never waits.
func queuePage(address string) {
	if !strings.HasPrefix(address, "https://") || len(address) > 500 || strings.ContainsAny(address, " \n\t") {
		return
	}
	u, err := url.Parse(address)
	if err != nil || trackSite(u.Hostname()) == "" || strings.Trim(u.Path, "/") == "" && u.RawQuery == "" {
		return // the front page is the website's own grade
	}
	pageGradeMu.Lock()
	defer pageGradeMu.Unlock()
	if r := pageGrades[address]; r != nil && time.Since(time.Unix(r.At, 0)) < trRefresh {
		return
	}
	if t, ok := pageTried[address]; ok && time.Since(t) < trRetry {
		return
	}
	select {
	case pageWaiting <- address:
		if len(pageTried) > 100000 {
			clear(pageTried)
		}
		pageTried[address] = time.Now()
	default:
	}
}

func savePage(r *trackRating) {
	pageGradeMu.Lock()
	defer pageGradeMu.Unlock()
	pageGrades[r.Site] = r
	if f, err := os.OpenFile(pageRatingsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		b, _ := json.Marshal(r)
		f.Write(append(b, '\n'))
		f.Close()
	}
}

// pageLook measures the pages side by side from one country.
func pageLook(queue string, addresses []string) map[string]*trackRating {
	got := map[string]*trackRating{}
	var mu sync.Mutex
	var wait sync.WaitGroup
	for _, a := range addresses {
		wait.Go(func() {
			raw, err := darkShotFromFirst(queue, a, false)
			var seen blockedSeen
			if err == nil {
				err = json.Unmarshal(raw, &seen)
			}
			if err != nil {
				log.Printf("page grade (%s) of %s: %v", queue, a, err)
				return
			}
			r := fromBlocked(a, seen)
			mu.Lock()
			got[a] = r
			mu.Unlock()
		})
	}
	wait.Wait()
	return got
}

func pageGrader() {
	day, done := "", 0
	for first := range pageWaiting {
		batch := []string{first}
		time.Sleep(2 * time.Second) // the other results of the same search arrive
		for len(batch) < pageBatch && len(pageWaiting) > 0 {
			batch = append(batch, <-pageWaiting)
		}
		if today := time.Now().Format("2006-01-02"); today != day {
			day, done = today, 0
		}
		if done >= pagesPerDay {
			continue
		}
		done += len(batch)
		us := pageLook("queue-grade", batch)
		var measured []string
		for a, r := range us {
			shown := *r
			savePage(&shown) // the result shows it at once
			measured = append(measured, a)
		}
		if len(measured) == 0 {
			continue
		}
		var eu, jp map[string]*trackRating
		if euGrading() {
			eu = pageLook("queue-grade-eu", measured)
		}
		if _, err := os.Stat(fsData + "/darkshots/exit-jp.txt"); err == nil {
			jp = pageLook("queue-grade-jp", measured)
		}
		for _, a := range measured {
			r := *us[a]
			r.EU, r.JP = eu[a], jp[a]
			if r.EU != nil || r.JP != nil {
				savePage(&r)
			}
		}
	}
}

// pageBadge is the score at the end of a result's line: the page's own once it has one, else the website's.
func pageBadge(host, address string) string {
	pageLoad()
	queuePage(address)
	site := trackBadge(host) // the website still gets its own grade in the background
	pageGradeMu.RLock()
	r := pageGrades[address]
	pageGradeMu.RUnlock()
	if r == nil {
		return site
	}
	n := trOut10(r.Score)
	tip := fmt.Sprintf("Privacy score of this page: %d out of 10 (10 = no trackers seen) from the US", n)
	if r.EU != nil {
		tip += fmt.Sprintf(", %d from the EU", trOut10(r.EU.Score))
	}
	if r.JP != nil {
		tip += fmt.Sprintf(", %d from Japan", trOut10(r.JP.Score))
	}
	col := trColor10(n)
	return `<a href="/site/` + url.PathEscape(trackSite(host)) + `#privacy" title="` + html.EscapeString(tip+": "+trWhat(r)) + `" style="margin-left:8px;display:inline-block;padding:0 8px;border-radius:12px;border:1.5px solid ` + col +
		`;color:` + col + `;font:700 12px/17px system-ui,sans-serif;text-decoration:none;white-space:nowrap;vertical-align:1px">` + fmt.Sprintf("%d/10 page", n) + `</a>`
}
