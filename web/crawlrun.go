package main

// The crawl card of /live: what the forum crawl on Scrapy Cloud (the spider "forum", /srv/uploads/flowcrawl/scrapycloud) is doing.
// The last jobs come from Scrapy Cloud's API and their numbers from the job logs (both cached for a minute; the key stays on this
// box and is never sent to visitors).

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type crRunInfo struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Reason  string `json:"reason"`
	Started string `json:"started"`
	Updated string `json:"updated"`
	Posts   int    `json:"posts"`  // posts sent to the ingest
	Forums  int    `json:"forums"` // forums the job is done with

	// for the Queue tab (queuelive.go): the forums done last, those with the most new topics, and all in the order done
	latest, most, wall []crForumDone
}

type crForumDone struct {
	Forum  string `json:"forum"`
	Topics int    `json:"topics"`
	At     int64  `json:"at"` // milliseconds
}

const crProject = "886541"

var (
	crMu    sync.Mutex
	crAt    time.Time
	crData  []crRunInfo
	crDone  = map[string]crRunInfo{} // finished jobs do not change any more: their logs are read once
	crSent  = regexp.MustCompile(`sending (\d+) posts to the ingest`)
	crLost  = regexp.MustCompile(`these (\d+) posts were not accepted`)
	crForum = regexp.MustCompile(`"time":(\d+),.*\[forum\] \S+ ([a-z0-9.\-]+): (\d+) topics"`)
)

func crGet(url string) *http.Response {
	key, err := os.ReadFile(fsSecrets + "/zyte_api_key")
	if err != nil {
		return nil
	}
	req, _ := http.NewRequest("GET", url, nil)
	req.SetBasicAuth(strings.TrimSpace(string(key)), "")
	req.Header.Set("User-Agent", "flowsearch-live")
	c := http.Client{Timeout: 15 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil
	}
	return resp
}

// crCount reads a job's log and adds up the posts sent and the forums finished.
func crCount(info *crRunInfo) bool {
	resp := crGet("https://storage.zyte.com/logs/" + info.ID + "?count=100000")
	if resp == nil {
		return false
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if m := crSent.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			info.Posts += n
		} else if m := crLost.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			info.Posts -= n
		} else if m := crForum.FindStringSubmatch(line); m != nil {
			info.Forums++
			at, _ := strconv.ParseInt(m[1], 10, 64)
			n, _ := strconv.Atoi(m[3])
			f := crForumDone{Forum: m[2], Topics: n, At: at}
			info.latest = append(info.latest, f)
			if n > 0 {
				info.most = append(info.most, f)
			}
		}
	}
	// newest first, eight of them; and the eight with the most new topics
	info.wall = slices.Clone(info.latest)
	slices.Reverse(info.latest)
	info.latest = info.latest[:min(8, len(info.latest))]
	slices.SortStableFunc(info.most, func(a, b crForumDone) int { return b.Topics - a.Topics })
	info.most = info.most[:min(8, len(info.most))]
	return sc.Err() == nil
}

func crawlRunsFromScrapy() []crRunInfo {
	resp := crGet("https://app.zyte.com/api/jobs/list.json?project=" + crProject + "&spider=forum&count=48") // a day of jobs, for the totals of the Queue tab
	if resp == nil {
		return nil
	}
	defer resp.Body.Close()
	var j struct {
		Jobs []struct {
			ID      string `json:"id"`
			State   string `json:"state"`
			Reason  string `json:"close_reason"`
			Started string `json:"started_time"`
			Updated string `json:"updated_time"`
		} `json:"jobs"`
	}
	if json.NewDecoder(resp.Body).Decode(&j) != nil {
		return nil
	}
	utc := func(t string) string { // the times are UTC, written without saying so
		if t == "" {
			return ""
		}
		return t + "Z"
	}
	out := []crRunInfo{}
	for _, r := range j.Jobs {
		info := crRunInfo{ID: r.ID, State: r.State, Reason: r.Reason, Started: utc(r.Started), Updated: utc(r.Updated)}
		if old, ok := crDone[r.ID]; ok {
			info = old
		} else if r.State != "pending" && crCount(&info) && r.State == "finished" {
			crDone[r.ID] = info
		}
		out = append(out, info)
	}
	return out
}

// crawlJobs: the newest forum jobs, newest first, asked for at most every 20 seconds (also after a failure).
func crawlJobs() []crRunInfo {
	crMu.Lock()
	defer crMu.Unlock()
	if time.Since(crAt) > 20*time.Second {
		if runs := crawlRunsFromScrapy(); runs != nil {
			crData = runs
		}
		crAt = time.Now()
	}
	return crData
}

func apiCrawlRun(w http.ResponseWriter, r *http.Request) {
	list, _ := os.ReadFile("/srv/uploads/flowcrawl/scrapycloud/flowspider/discourse.txt")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	runs := crawlJobs()
	json.NewEncoder(w).Encode(map[string]any{"runs": runs[:min(5, len(runs))], "forums": len(strings.Fields(string(list)))})
}

func init() { go crawlJobs() } // the logs of old jobs are read once, right after the start
