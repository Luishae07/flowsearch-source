"""Starts the next crawl on Scrapy Cloud if none is waiting or running (the free unit runs one job at a time and ends it
after an hour). Run by flowsearch-scrapycloud.timer.  python3 -I start.py"""
import base64
import json
import sys
import urllib.parse
import urllib.request

PROJECT = 886541
SPIDERS = ("flow", "forum")  # normal websites and Discourse forums take turns: the free unit runs one job at a time
LAST = "/media/data/mysearch/scrapycloud_last_spider.txt"
HERE = "/srv/uploads/flowcrawl/scrapycloud/"
INGEST = "https://ingest.flowsearch.org"  # the permanent address (named tunnel); the quick tunnel answers 404


def read(path):
    with open(path) as f:
        return f.read().strip()


AUTH = "Basic " + base64.b64encode((read("/srv/secrets/zyte_api_key") + ":").encode()).decode()


def api(url, data=None):
    body = urllib.parse.urlencode(data).encode() if data else None
    request = urllib.request.Request(url, data=body, headers={"Authorization": AUTH, "User-Agent": "flowsearch-deploy/1.0"})
    with urllib.request.urlopen(request, timeout=60) as r:
        return json.load(r)


for state in () if "now" in sys.argv else ("pending", "running"):  # "now": queue one even if a job is still going
    jobs = api("https://app.zyte.com/api/jobs/list.json?project=%d&state=%s" % (PROJECT, state))["jobs"]
    if jobs:
        print(state, "already:", jobs[0]["id"])
        sys.exit(0)
try:
    spider = SPIDERS[(SPIDERS.index(read(LAST)) + 1) % len(SPIDERS)]
except (OSError, ValueError):
    spider = SPIDERS[0]
job = {"project": PROJECT, "spider": spider, "ingest": INGEST, "token": read("/srv/secrets/mysearch_token")}
# short jobs: a submitted website waits at most 25 minutes
if spider == "forum":
    job["minutes"] = 25
else:
    job["job_settings"] = json.dumps({"CLOSESPIDER_TIMEOUT": 25 * 60})
answer = api("https://app.zyte.com/api/run.json", job)
if answer.get("status") != "ok":
    sys.exit("not started: %s" % answer)
with open(LAST, "w") as f:
    f.write(spider)
print("started", answer.get("jobid"), spider)
