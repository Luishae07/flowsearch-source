package main

// GET /api/queue: what the crawl machine (Scrapy Cloud, one job at a time) is doing and what comes next, for the Queue tab
// of /live. Only the kind of each job and how many websites it holds go out: never addresses (they can be somebody's
// submission) and never the job arguments, which hold the ingest password.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type queueJob struct {
	ID       string `json:"id"`
	What     string `json:"what"`
	Detail   string `json:"detail"`
	State    string `json:"state"`
	Reason   string `json:"reason"`
	Started  string `json:"started"`
	Updated  string `json:"updated"`
	Kind     string `json:"kind"`    // the spider: forum, flow, grade, scan
	Minutes  int    `json:"minutes"` // about how long such a job runs at most
	Read     int    `json:"read"`    // web addresses read so far
	Posts    int    `json:"posts"`   // forum jobs: posts sent to the index
	Forums   int    `json:"forums"`  // forum jobs: forums done
	Why      string `json:"why"`     // its place in the line
	priority int
}

// queueLimit: about how long a job of this kind runs at the most, in minutes.
func queueLimit(spider string, args map[string]any) int {
	switch spider {
	case "forum":
		if m, err := strconv.Atoi(fmt.Sprint(args["minutes"])); err == nil && m > 0 {
			return m + 3
		}
		return 51
	case "grade":
		return 10
	case "scan":
		return 4
	}
	if args["page"] != nil {
		return 2
	}
	return 55
}

func queueWhy(priority int) string {
	switch {
	case priority >= 4:
		return "asked for by an owner: goes first"
	case priority == 3:
		return "high"
	case priority == 2:
		return "daily"
	}
	return "when nothing else waits"
}

var (
	quMu   sync.Mutex
	quAt   time.Time
	quData map[string]any
)

func queueWords(spider string, args map[string]any) (what, detail string) {
	text := func(k string) string { s, _ := args[k].(string); return s }
	count := func(k string) string {
		n := len(strings.FieldsFunc(text(k), func(r rune) bool { return r == '\n' }))
		if n == 1 {
			return "1 website"
		}
		return strconv.Itoa(n) + " websites"
	}
	switch spider {
	case "forum":
		return "Forums", "Discourse forums, newest topics"
	case "grade":
		return "Privacy grades", count("sites")
	case "scan":
		return "Sitemap check", "robots.txt and sitemaps of 1 website"
	case "flow":
		if text("page") != "" {
			return "One page", "asked for by a website's owner"
		}
		if text("only") != "" {
			return "Website crawl", count("only") + " from the webmaster tools"
		}
		return "Web crawl", "websites from the seed list"
	}
	return spider, ""
}

// queueJobs asks Scrapy Cloud for the jobs of one state.
func queueJobs(state string, most int) ([]queueJob, bool) {
	resp := crGet("https://app.zyte.com/api/jobs/list.json?project=" + crProject + "&state=" + state + "&count=" + strconv.Itoa(most))
	if resp == nil {
		return nil, false
	}
	defer resp.Body.Close()
	var j struct {
		Jobs []struct {
			ID       string         `json:"id"`
			Spider   string         `json:"spider"`
			Reason   string         `json:"close_reason"`
			Started  string         `json:"started_time"`
			Updated  string         `json:"updated_time"`
			Priority int            `json:"priority"`
			Args     map[string]any `json:"spider_args"`
			Read     int            `json:"responses_received"`
		} `json:"jobs"`
	}
	if json.NewDecoder(resp.Body).Decode(&j) != nil {
		return nil, false
	}
	utc := func(t string) string {
		if t == "" {
			return ""
		}
		return t + "Z"
	}
	out := []queueJob{}
	for _, r := range j.Jobs {
		what, detail := queueWords(r.Spider, r.Args)
		out = append(out, queueJob{ID: r.ID, What: what, Detail: detail, State: state, Reason: r.Reason, Started: utc(r.Started), Updated: utc(r.Updated),
			Kind: r.Spider, Minutes: queueLimit(r.Spider, r.Args), Read: r.Read, Why: queueWhy(r.Priority), priority: r.Priority})
		if r.Spider == "forum" {
			out[len(out)-1].Why = "regular: fills the free time"
		}
	}
	return out, true
}

func apiQueue(w http.ResponseWriter, r *http.Request) {
	forums := map[string]crRunInfo{} // what the forum jobs have sent, read from their logs (crawlrun.go)
	for _, j := range crawlJobs() {
		forums[j.ID] = j
	}
	quMu.Lock()
	defer quMu.Unlock()
	if time.Since(quAt) > 8*time.Second {
		running, a := queueJobs("running", 5)
		waiting, b := queueJobs("pending", 30)
		done, c := queueJobs("finished", 60) // enough for a day: the timeline and the totals
		// next come the higher priorities; among equal ones, the job asked for first
		sort.SliceStable(waiting, func(i, j int) bool {
			if waiting[i].priority != waiting[j].priority {
				return waiting[i].priority > waiting[j].priority
			}
			return waiting[i].Updated < waiting[j].Updated
		})
		for _, list := range [][]queueJob{running, done} {
			for i := range list {
				if f, ok := forums[list[i].ID]; ok {
					list[i].Posts, list[i].Forums = f.Posts, f.Forums
				}
			}
		}
		// the forum job to show up close: the running one, else the newest finished one
		var close map[string]any
		for _, j := range append(append([]queueJob{}, running...), done...) {
			if f, ok := forums[j.ID]; ok && len(f.latest) > 0 {
				list, _ := os.ReadFile("/srv/uploads/flowcrawl/scrapycloud/flowspider/discourse.txt")
				wall := make([][]any, len(f.wall))
				for i, d := range f.wall {
					wall[i] = []any{d.Forum, d.Topics}
				}
				close = map[string]any{"wall": wall, "id": j.ID, "running": j.State == "running","latest": f.latest, "most": f.most, "forums": f.Forums, "all": len(strings.Fields(string(list))), "posts": f.Posts}
				break
			}
		}
		quData = map[string]any{"ok": a && b && c, "running": running, "next": waiting, "done": done, "grades_gathering": len(trLine), "forum": close}
		quAt = time.Now()
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(quData)
}

func init() { http.HandleFunc("/api/queue", apiQueue) }
