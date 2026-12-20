package main

// Privacy grades are measured by Flowsearch's own browser (../darkshot, the "grade" queue): it opens the front page
// through the VPN with nothing blocking, and tells which hosts the page loaded things from. Those are matched against the
// lists uBlock Origin uses (cmd/trackerlist). Only the front page, and robots.txt is respected.

import (
	"encoding/json"
	"log"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	gradeAtOnce = 10   // pages side by side in each browser
	gradePerDay = 8000 // websites a day at most
)

// trSubmitter takes the waiting sites and grades them one by one, a few at a time.
// trPriority: the sites a person asked for with "Sniff again". They are taken before everything else, whatever the line holds.
var trPriority = make(chan string, 200)

func trSubmitter() {
	go regradeFeed()
	day, done := "", 0
	busy := make(chan struct{}, gradeAtOnce)
	for {
		var site string
		first := false
		select { // a person waiting goes first
		case site = <-trPriority:
			first = true
		default:
			select {
			case site = <-trPriority:
				first = true
			case site = <-trLine:
			}
		}
		if today := time.Now().Format("2006-01-02"); today != day {
			day, done = today, 0
		}
		if done >= gradePerDay && !first {
			continue // it comes up again on a later search
		}
		done++
		if !first { // a person's request does not wait for a free place among the bulk ones
			busy <- struct{}{}
		}
		go func(site string, first bool) {
			defer func() {
				if !first {
					<-busy
				}
			}()
			if first {
				setSniffStage(site, "The US browser is loading the page")
			}
			look := func(queue string) (*trackRating, error) {
				raw, err := darkShotFromFirst(queue, "https://"+site, first)
				var seen blockedSeen
				if err == nil {
					err = json.Unmarshal(raw, &seen)
				}
				if err != nil {
					return nil, err
				}
				return fromBlocked(site, seen), nil
			}
			var eu, jp *trackRating
			euLook := func() {
				if euGrading() {
					var err error
					if eu, err = look("queue-grade-eu"); err != nil {
						log.Printf("EU privacy grade of %s: %v", site, err)
					}
				}
			}
			jpLook := func() {
				if _, err := os.Stat(fsData + "/darkshots/exit-jp.txt"); err == nil {
					if jp, err = look("queue-grade-jp"); err != nil {
						log.Printf("Japan privacy grade of %s: %v", site, err)
					}
				}
			}
			// only one VPN tunnel is up at a time and changing country takes about a minute: grades in the background
			// stay in the US, the views from the EU and Japan are measured when a person presses the button, after the US one
			us, err := look("queue-grade")
			if err == nil {
				if old := trGet(site); old != nil { // an earlier look from there is kept until it is measured again
					eu, jp, us.JP = old.EU, old.JP, old.JP
				}
				if first {
					setSniffStage(site, "Counting the trackers")
					saveGrade(site, us, eu)
					euLook()
					jpLook()
					us.JP = jp
				}
			}
			if err != nil {
				log.Printf("privacy grade of %s: %v", site, err)
				noteSniffFailure(site, err)
				if strings.Contains(err.Error(), "robots.txt does not allow") {
					noteRefused(site)
				}
				return
			}
			saveGrade(site, us, eu)
		}(site, first)
	}
}

// The sites whose robots.txt keeps our sniffer out, one name a line, so that their page can say why there is no score.
var (
	refusedMu   sync.Mutex
	refusedSet  map[string]bool
	refusedFile = fsData + "/grade-refused.txt"
)

func refusedLoad() {
	if refusedSet == nil {
		refusedSet = map[string]bool{}
		raw, _ := os.ReadFile(refusedFile)
		for _, site := range strings.Fields(string(raw)) {
			refusedSet[site] = true
		}
	}
}

func gradeRefused(site string) bool {
	refusedMu.Lock()
	defer refusedMu.Unlock()
	refusedLoad()
	return refusedSet[site]
}

func noteRefused(site string) {
	refusedMu.Lock()
	defer refusedMu.Unlock()
	refusedLoad()
	if refusedSet[site] {
		return
	}
	refusedSet[site] = true
	if f, err := os.OpenFile(refusedFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		f.WriteString(site + "\n")
		f.Close()
	}
}

// regradeFeed: the websites listed in darkshots/regrade.txt are measured again, one put in line whenever the line is
// empty, so that anything asked for meanwhile does not wait behind them all. After a restart the done ones are skipped.
func regradeFeed() {
	list := fsData + "/darkshots/regrade.txt"
	raw, err := os.ReadFile(list)
	if err != nil {
		return
	}
	sites := strings.Fields(string(raw))
	// The line is only in memory (a restart of the web server empties it), so the list only counts as done when every
	// site on it has a grade or is known to be refused: until then it is gone through again after the line has run empty.
	for {
		left := 0
		for _, site := range sites {
			if r := trGet(site); r != nil && r.Method == "ublock" && r.At > 1796723658 || gradeRefused(site) {
				continue
			}
			left++
			for len(trLine) > 0 {
				time.Sleep(time.Second)
			}
			trLine <- site
		}
		if left == 0 {
			break
		}
		time.Sleep(10 * time.Minute) // the last ones are still being looked at; sites that fail get another try later
	}
	os.Rename(list, list+".done")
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
	Named    []string `json:"named"`    // hosts the page's code names, whether or not they were loaded
	URLs     []string `json:"urls"`     // the full addresses that were blocked
	CodeURLs []string `json:"codeurls"` // the full addresses the code names
}

// How much a company weighs, on top of the requests. Our own judgement: 3 for those that build a profile of people
// across many websites or record what they do on a page, 0 for visitor counters made to work without that, 1 for the rest.
var trWeights = map[string]int{
	// advertising profiles across the web
	"doubleclick.net": 3, "googlesyndication.com": 3, "googleadservices.com": 3, "google.com": 3, "facebook.net": 3, "facebook.com": 3, "criteo.com": 3, "criteo.net": 3,
	"amazon-adsystem.com": 3, "rubiconproject.com": 3, "pubmatic.com": 3, "adnxs.com": 3, "openx.net": 3, "casalemedia.com": 3, "taboola.com": 3, "outbrain.com": 3,
	"tiktok.com": 3, "adsrvr.org": 3, "bidswitch.net": 3, "rezync.com": 3, "zqtk.net": 3, "bluekai.com": 3, "demdex.net": 3, "krxd.net": 3, "rlcdn.com": 3, "id5-sync.com": 3,
	// recording what visitors do
	"hotjar.com": 3, "clarity.ms": 3, "fullstory.com": 3, "mouseflow.com": 3, "smartlook.com": 3, "yandex.ru": 3,
	// counting without following people around
	"plausible.io": 0, "usefathom.com": 0, "simpleanalytics.com": 0, "simpleanalyticscdn.com": 0, "goatcounter.com": 0, "matomo.cloud": 0, "cloudflareinsights.com": 0,
}

func trWeight(company string) int {
	if w, ok := trWeights[company]; ok {
		return w
	}
	return 1
}

// fromBlocked: every blocked request is a point against the site, its own company's trackers too, and every company
// adds its weight, whether it was blocked or only named in the code.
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
	// companies on the lists that the code names but that were not seen loading: they count like the blocked ones
	var coded []string
	had := map[string]bool{regDomain(site): true}
	for _, h := range seen.Hosts {
		had[regDomain(h)] = true
	}
	for _, h := range seen.Named {
		if n := regDomain(h); !had[n] && (inTrackList(trAd, h) || inTrackList(trTr, h)) {
			had[n] = true
			coded = append(coded, n)
			if inTrackList(trAd, h) {
				ads[n] = true
			} else {
				trk[n] = true
			}
		}
	}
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
	sort.Strings(coded)
	points := seen.Blocked
	weighed := map[string]bool{}
	for _, h := range seen.Hosts {
		if n := regDomain(h); !weighed[n] {
			weighed[n] = true
			points += trWeight(n)
		}
	}
	for _, n := range coded {
		points += trWeight(n)
	}
	if len(coded) > 15 {
		coded = coded[:15]
	}
	// the full addresses, to be shown: all that were blocked, and the code's addresses of the companies counted from it
	blocked := seen.URLs[:min(len(seen.URLs), 60)]
	isCoded := map[string]bool{}
	for _, c := range coded {
		isCoded[c] = true
	}
	var codeURLs []string
	for _, u := range seen.CodeURLs {
		if p, err := url.Parse(u); err == nil && isCoded[regDomain(p.Hostname())] && len(codeURLs) < 30 {
			codeURLs = append(codeURLs, u)
		}
	}
	points += len(codeURLs) // each address in the code counts like a blocked request
	return &trackRating{BlockedURLs: blocked, CodeURLs: codeURLs, Coded: coded, Site: site, Grade: trGrade(points), Score: points, Ads: len(ads), Track: len(trk), Names: names, Reqs: seen.Blocked + len(codeURLs), At: time.Now().Unix(), Method: "ublock", Accepted: seen.Accepted}
}

func saveGrade(site string, rating, eu *trackRating) {
	rating.EU = eu
	grdMu.Lock()
	trRatings[site] = rating
	grdMu.Unlock()
	purgeSoon(site) // the cached page must show this grade
	if file, err := os.OpenFile(trackRatingsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		b, _ := json.Marshal(rating)
		file.Write(append(b, '\n'))
		file.Close()
	}
}
