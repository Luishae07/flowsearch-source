"""The Sitemaps and robots.txt tabs of the webmaster tools: reads one website's robots.txt and the sitemaps it lists (or
the usual file names, if it lists none) and reports what is in them to POST /api/scanjob.

Job arguments: site, report (the address that takes the result), token."""
import gzip
import html
import json
import re
import time
import urllib.error
import urllib.request

import scrapy
from scrapy import signals
from twisted.internet import threads

GUESSES = ("/sitemap.xml", "/sitemap_index.xml")
SITEMAPS, CHILDREN, COUNTED, SHOWN = 20, 50, 10, 100  # listed sitemaps, children of an index, children counted, addresses shown


class ScanSpider(scrapy.Spider):
    name = "scan"
    custom_settings = {"CLOSESPIDER_TIMEOUT": 4 * 60, "ROBOTSTXT_OBEY": False, "HTTPERROR_ALLOW_ALL": True, "DOWNLOAD_MAXSIZE": 20 * 1024 * 1024}
    # robots.txt and the sitemaps are the files a site puts there for crawlers; nothing else is read

    def __init__(self, site="", report="", token="", **kwargs):
        super().__init__(**kwargs)
        self.site, self.report, self.token = site.strip(), report, token
        self.result = {"site": self.site, "robots": "not reachable", "robots_code": 0, "robots_body": "", "found_by": "", "listed": 0, "sitemaps": []}

    @classmethod
    def from_crawler(cls, crawler, *args, **kwargs):
        spider = super().from_crawler(crawler, *args, **kwargs)
        crawler.signals.connect(spider.finish, signal=signals.spider_closed)
        return spider

    async def start(self):
        for request in self.start_requests():
            yield request

    def start_requests(self):
        yield scrapy.Request("https://%s/robots.txt" % self.site, self.robots, errback=self.nothing, dont_filter=True)

    def nothing(self, failure):
        self.logger.info("not reachable: %s", failure.value)

    def robots(self, response):
        out = self.result
        out["robots_code"] = response.status
        listed = []
        if response.status == 200:
            body = response.body[:100000].decode("utf-8", "replace")
            out["robots_body"] = body
            listed = [m.strip() for m in re.findall(r"(?im)^\s*sitemap\s*:\s*(\S+)", body)]
            out["robots"] = "found"  # the robots.txt tab looks for exactly this word
        else:
            out["robots"] = "missing (the site answered %d)" % response.status
        listed = [a for a in dict.fromkeys(listed) if a.startswith(("http://", "https://"))]
        if listed:
            out["found_by"], out["listed"] = "robots", len(listed)
            addresses = listed[:SITEMAPS]
        else:
            addresses = ["https://%s%s" % (self.site, path) for path in GUESSES]
        for address in addresses:
            entry = {"addr": address, "error": "", "index": False, "total": 0, "locs": [], "children": []}
            yield scrapy.Request(address, self.sitemap, cb_kwargs={"entry": entry, "guess": not listed}, errback=self.failed,
                                 meta={"entry": entry, "guess": not listed}, dont_filter=True)

    def failed(self, failure):
        entry = failure.request.meta["entry"]
        if not failure.request.meta["guess"]:
            entry["error"] = "not reachable"
            self.result["sitemaps"].append(entry)

    @staticmethod
    def read(response):
        body = response.body
        if body[:2] == b"\x1f\x8b":
            body = gzip.decompress(body)
        text = body.decode("utf-8", "replace")
        found = [html.unescape(m.strip()) for m in re.findall(r"<loc>\s*(?:<!\[CDATA\[)?\s*([^<\]]+?)\s*(?:\]\]>)?\s*</loc>", text)]
        return text, found

    def sitemap(self, response, entry, guess):
        text, found = self.read(response) if response.status == 200 else ("", [])
        is_map = "<urlset" in text[:3000] or "<sitemapindex" in text[:3000]
        if not is_map:
            if not guess:
                entry["error"] = "the site answered %d" % response.status if response.status != 200 else "this is not a sitemap"
                self.result["sitemaps"].append(entry)
            return
        if guess:
            self.result["found_by"] = "guess"
        entry["total"] = len(found)
        entry["index"] = "<sitemapindex" in text[:3000]
        self.result["sitemaps"].append(entry)
        if not entry["index"]:
            entry["locs"] = found[:SHOWN]
            return
        for number, address in enumerate(found[:CHILDREN]):
            child = {"addr": address, "total": None, "error": ""}
            entry["children"].append(child)
            if number < COUNTED and address.startswith(("http://", "https://")):
                yield scrapy.Request(address, self.child, cb_kwargs={"child": child}, dont_filter=True)

    def child(self, response, child):
        if response.status != 200:
            child["error"] = "the site answered %d" % response.status
            return
        child["total"] = len(self.read(response)[1])

    def finish(self, spider, reason):
        self.result["scanned"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        return threads.deferToThread(self.send)

    def send(self):
        request = urllib.request.Request(self.report, data=json.dumps(self.result).encode(),
                                         headers={"Authorization": "Bearer " + self.token, "Content-Type": "application/json", "User-Agent": "MySearchBot/1.0"})
        with urllib.request.urlopen(request, timeout=120) as r:
            self.logger.info("scan of %s reported: %s", self.site, r.read(200))
