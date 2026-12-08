package main

// The forum crawl runs on Scrapy Cloud (the spider "forum"), so the Sources card of the Forums tab shows its newest job (crawlrun.go).

// forumCrawlCloud: the newest forum job, in the words the Forums tab's script knows.
func forumCrawlCloud() map[string]any {
	runs := crawlJobs()
	if runs == nil {
		return map[string]any{"status": "unknown"}
	}
	if len(runs) == 0 {
		return map[string]any{"status": "none"}
	}
	r := runs[0]
	status, conclusion := "in_progress", ""
	switch r.State {
	case "pending":
		status = "queued"
	case "finished":
		status, conclusion = "completed", "success"
		if r.Reason != "finished" && r.Reason != "closespider_timeout" {
			conclusion = r.Reason
		}
	}
	return map[string]any{"status": status, "conclusion": conclusion, "started": r.Started, "updated": r.Updated, "posts": r.Posts, "forums": r.Forums}
}
