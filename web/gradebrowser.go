package main

// Privacy grades are measured by Flowsearch's own browser (../darkshot, the "grade" queue): it opens the front page
// through the VPN with nothing blocking, and tells which hosts the page loaded things from. Those are matched against the
// lists uBlock Origin uses (cmd/trackerlist). Only the front page, and robots.txt is respected.

import (
	"encoding/json"
	"log"
	"os"
	"sort"
	"time"
)

const (
	gradeAtOnce = 8    // pages side by side in each browser
	gradePerDay = 3000 // websites a day at most
)

// trSubmitter takes the waiting sites and grades them one by one, a few at a time.
func trSubmitter() {
	day, done := "", 0
	busy := make(chan struct{}, gradeAtOnce)
	for site := range trLine {
		if today := time.Now().Format("2006-01-02"); today != day {
			day, done = today, 0
		}
		if done >= gradePerDay {
			continue // it comes up again on a later search
		}
		done++
		busy <- struct{}{}
		go func(site string) {
			defer func() { <-busy }()
			look := func(queue string) (*trackRating, error) {
				raw, err := darkShotFrom(queue, "https://"+site)
				var seen blockedSeen
				if err == nil {
					err = json.Unmarshal(raw, &seen)
				}
				if err != nil {
					return nil, err
				}
				return fromBlocked(site, seen), nil
			}
			var eu *trackRating
			other := make(chan struct{})
			go func() { // the EU view at the same time
				defer close(other)
				if euGrading() {
					var err error
					if eu, err = look("queue-grade-eu"); err != nil {
						log.Printf("EU privacy grade of %s: %v", site, err)
					}
				}
			}()
			us, err := look("queue-grade")
			<-other
			if err != nil {
				log.Printf("privacy grade of %s: %v", site, err)
				return
			}
			saveGrade(site, us, eu)
		}(site)
	}
}

// euGrading: the EU worker has been up (it writes down its address when it starts).
func euGrading() bool {
	_, err := os.Stat(fsData + "/darkshots/exit-eu.txt")
	return err == nil
}

type blockedSeen struct {
	Blocked int      `json:"blocked"` // requests uBlock Origin stopped
	Hosts    []string `json:"hosts"`    // where they were going
	Accepted bool     `json:"accepted"` // a cookie banner's "accept" button was pressed first
}

// fromBlocked: every blocked request is a point against the site, its own company's trackers too.
func fromBlocked(site string, seen blockedSeen) *trackRating {
	ads, trk := map[string]bool{}, map[string]bool{}
	for _, h := range seen.Hosts {
		if inTrackList(trAd, h) {
			ads[regDomain(h)] = true
		} else {
			trk[regDomain(h)] = true
		}
	}
	var names, others []string
	for n := range ads {
		delete(trk, n)
		names = append(names, n)
	}
	for n := range trk {
		others = append(others, n)
	}
	sort.Strings(names)
	sort.Strings(others)
	names = append(names, others...)
	if len(names) > 12 {
		names = names[:12]
	}
	return &trackRating{Site: site, Grade: trGrade(seen.Blocked), Score: seen.Blocked, Ads: len(ads), Track: len(trk), Names: names, Reqs: seen.Blocked, At: time.Now().Unix(), Method: "ublock", Accepted: seen.Accepted}
}

func saveGrade(site string, rating, eu *trackRating) {
	rating.EU = eu
	grdMu.Lock()
	trRatings[site] = rating
	grdMu.Unlock()
	if file, err := os.OpenFile(trackRatingsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		b, _ := json.Marshal(rating)
		file.Write(append(b, '\n'))
		file.Close()
	}
}
