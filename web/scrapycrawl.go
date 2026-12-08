package main

// Crawls started by the webmaster tools run on Scrapy Cloud: the spider "flow" (/srv/uploads/flowcrawl/scrapycloud) with
// one website or one page. The free unit runs one job at a time, so such a job is queued with the highest priority and
// starts when the running one ends.

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func scrapyRun(args url.Values) {
	key, err := os.ReadFile(fsSecrets + "/zyte_api_key")
	token, err2 := os.ReadFile(fsSecrets + "/mysearch_token")
	if err != nil || err2 != nil {
		log.Printf("scrapy cloud: a key file is missing: %v %v", err, err2)
		return
	}
	args.Set("project", crProject)
	if args.Get("spider") == "" {
		args.Set("spider", "flow")
	}
	if args.Get("priority") == "" {
		args.Set("priority", "4")
	}
	if args.Get("spider") == "flow" {
		args.Set("ingest", "https://ingest.flowsearch.org")
	}
	args.Set("token", strings.TrimSpace(string(token)))
	req, _ := http.NewRequest("POST", "https://app.zyte.com/api/run.json", strings.NewReader(args.Encode()))
	req.SetBasicAuth(strings.TrimSpace(string(key)), "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "flowsearch-webmaster")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		log.Printf("scrapy cloud: the crawl of %s%s was not queued: %v", args.Get("only"), args.Get("page"), err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4000))
	var answer struct {
		Status string `json:"status"`
		Job    string `json:"jobid"`
	}
	if json.Unmarshal(body, &answer) != nil || answer.Status != "ok" {
		// the same crawl already waiting is answered with an error too: nothing is lost then
		log.Printf("scrapy cloud: the crawl of %q%q was not queued: HTTP %d %s", args.Get("only"), args.Get("page"), resp.StatusCode, body)
		return
	}
	log.Printf("scrapy cloud: job %s queued for %q%q", answer.Job, args.Get("only"), args.Get("page"))
}
