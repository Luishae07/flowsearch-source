"""The Flowsearch crawler as a Scrapy spider, for Scrapy Cloud. It reads sites from the seed list, follows links to a
limited number of further sites, and sends the pages in batches to the Flowsearch ingest.

Job arguments: ingest (address of the ingest), token (or the setting MYSEARCH_TOKEN), start (first site of the seed
list; random if left out), count (sites from there), pages (per site), follow (extra sites found in links).
For the webmaster tools: only (one website; "site<TAB>sitemap address" if a sitemap was sent) or page (one single
page), and lang (any, en or de)."""
import gzip
import html
import json
import pkgutil
import random
import re
import time
import urllib.error
import urllib.request
from urllib.parse import urldefrag, urlsplit

import scrapy
from scrapy import signals
from twisted.internet import defer, threads

BATCH = 10000  # pages per request to the ingest
BAD_TITLES = ("just a moment", "attention required", "access denied", "are you a robot")
SKIP_EXT = (".pdf", ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".zip", ".gz", ".mp4", ".mp3", ".css", ".js", ".xml", ".ico", ".woff", ".woff2",
            ".exe", ".dmg", ".apk")
# names that are machines or services of a site, not a front page worth reading
KEYWORDS = ("cdn", "akamai", "akadns", "edgekey", "edgesuite", "fastly", "cloudfront", "amazonaws", "azureedge", "azurewebsites", "trafficmanager", "gstatic",
            "googleapis", "googleusercontent", "googlesyndication", "googletagmanager", "google-analytics", "doubleclick", "ytimg", "fbcdn", "twimg", "mzstatic",
            "adnxs", "adsrvr", "criteo", "scorecardresearch", "omtrdc", "demdex", "taboola", "outbrain", "telemetry", "analytics", "tracking", "tracker",
            "sentry.io", "workers.dev", "pages.dev", "herokuapp", "firebaseio", "cloudapp", "nflxvideo", "alicdn", "aliyuncs", "myqcloud", "bdstatic",
            "dns-parking", "namebright", "2mdn", "awsdns", "root-servers")
PREFIXES = ("cdn", "static", "assets", "img", "images", "media", "content", "files", "download", "edge", "cache", "api", "gw", "ws", "push", "auth", "ns",
            "ns1", "ns2", "dns", "mail", "smtp", "mx", "pop", "imap", "ftp", "vpn", "proxy", "update", "updates", "mirror", "storage", "s3", "track", "stats",
            "metrics", "log", "logs", "pixel", "ads", "telemetry", "status", "dev", "test", "staging", "internal", "admin", "origin")


def bare_host(url):
    host = (urlsplit(url).hostname or "").lower()
    return host[4:] if host.startswith("www.") else host


def good_site(host):
    labels = host.split(".")
    return (4 <= len(host) <= 80 and 2 <= len(labels) <= 4 and all(labels) and not labels[-1].isdigit()
            and all(c.isascii() and (c.isalnum() or c in "-.") for c in host)
            and not any(k in host for k in KEYWORDS) and not (len(labels) > 2 and labels[0] in PREFIXES))


class FlowSpider(scrapy.Spider):
    name = "flow"

    def __init__(self, ingest="", token="", start=None, count=3000, pages=40, follow=2000, only="", page="", lang="any", **kwargs):
        super().__init__(**kwargs)
        self.ingest, self.token = ingest.rstrip("/"), token
        self.first, self.count = start, int(count)
        self.pages, self.follow = int(pages), int(follow)
        self.only, self.page, self.lang = only.strip(), page.strip(), lang
        self.size = BATCH
        if self.only:  # a submitted website: only this one, and what it reads shows up soon
            self.pages, self.follow, self.size = 5000, 0, 500
        if self.page:
            self.pages, self.follow = 1, 0
        self.asked = {}  # site -> pages requested from it
        self.batch, self.sending, self.sent, self.lost = [], [], 0, 0
        self.lock = defer.DeferredLock()  # one request to the ingest at a time

    @classmethod
    def from_crawler(cls, crawler, *args, **kwargs):
        spider = super().from_crawler(crawler, *args, **kwargs)
        spider.token = spider.token or crawler.settings.get("MYSEARCH_TOKEN", "")
        if not spider.ingest or not spider.token:
            raise ValueError("the job needs the arguments ingest and token")
        crawler.signals.connect(spider.finish, signal=signals.spider_closed)
        return spider

    def seeds(self):
        text = pkgutil.get_data("flowspider", "seeds.txt").decode("utf-8", "replace")
        sites = [line.strip() for line in text.splitlines() if line.strip() and not line.startswith("#")]
        first = int(self.first) if self.first is not None else random.randrange(len(sites))
        self.logger.info("reading %d sites from number %d of %d", self.count, first, len(sites))
        return sites[first:first + self.count]

    def front_page(self, site):
        url = site if site.startswith(("http://", "https://")) else "https://" + site
        host = bare_host(url)
        if not host or host in self.asked:
            return None
        self.asked[host] = 1
        # front pages of further sites wait until the links of the sites already open are read
        return scrapy.Request(url, self.parse, cb_kwargs={"site": host}, priority=-10)

    async def start(self):
        for request in self.start_requests():
            yield request

    def start_requests(self):
        if self.page:
            request = self.front_page(self.page)
            if request:
                yield request.replace(dont_filter=True)
            return
        if self.only:  # one website a line (the daily recrawl sends all of them together)
            for line in self.only.splitlines():
                address, _, sitemap = line.strip().partition("\t")
                request = self.front_page(address)
                if request:
                    yield request
                site = bare_host(address if "://" in address else "https://" + address)
                if sitemap.strip() and site in self.asked:
                    yield scrapy.Request(sitemap.strip(), self.sitemap, cb_kwargs={"site": site, "depth": 0}, priority=10, dont_filter=True)
            return
        for site in self.seeds():
            request = self.front_page(site)
            if request:
                yield request

    def sitemap(self, response, site, depth):
        """the pages a sitemap lists, and the sitemaps an index of sitemaps lists (of the submitted site only)"""
        body = response.body
        if body[:2] == b"\x1f\x8b":
            body = gzip.decompress(body)
        text = body.decode("utf-8", "replace")
        index = "<sitemapindex" in text[:2000]
        for found in re.findall(r"<loc>\s*(?:<!\[CDATA\[)?\s*([^<\]]+?)\s*(?:\]\]>)?\s*</loc>", text):
            url = html.unescape(found.strip())
            if bare_host(url) != site or not url.startswith(("http://", "https://")):
                continue
            if index:
                if depth < 3:
                    yield scrapy.Request(url, self.sitemap, cb_kwargs={"site": site, "depth": depth + 1}, priority=10)
            elif self.asked[site] < self.pages:
                self.asked[site] += 1
                yield scrapy.Request(url, self.parse, cb_kwargs={"site": site})

    def wanted_language(self, response):
        if self.lang not in ("en", "de"):
            return True
        said = (response.css("html::attr(lang)").get() or "").lower()
        if said:
            return said.startswith(self.lang)
        return self.lang == "de" and bare_host(response.url).endswith((".de", ".at", ".ch"))

    def parse(self, response, site):
        if not isinstance(response, scrapy.http.HtmlResponse):
            return
        title = " ".join((response.css("title::text").get() or "").split())
        text = response.xpath("//body//text()[not(ancestor::script or ancestor::style or ancestor::noscript or ancestor::template or ancestor::svg)]")
        text = " ".join(" ".join(text.getall()[:4000]).split())
        if text and not title.lower().startswith(BAD_TITLES) and self.wanted_language(response):
            description = response.css('meta[name="description"]::attr(content), meta[property="og:description"]::attr(content)').get() or ""
            self.batch.append({"url": response.url, "title": title[:250], "description": description.strip()[:400], "text": text[:3000], "source": ""})
            if len(self.batch) >= self.size:
                self.flush()
        for href in response.css("a[href]::attr(href)").getall()[:400]:
            try:
                url = urldefrag(response.urljoin(href.strip()))[0]
                host = bare_host(url)
                path = urlsplit(url).path.lower()
            except ValueError:
                continue
            if not url.startswith(("http://", "https://")) or path.endswith(SKIP_EXT):
                continue
            if host == site:
                if self.asked[site] < self.pages:
                    self.asked[site] += 1
                    yield scrapy.Request(url, self.parse, cb_kwargs={"site": site})
            elif self.follow > 0 and host not in self.asked and good_site(host):
                request = self.front_page(host)
                if request:
                    self.follow -= 1
                    yield request

    def flush(self):
        pages, self.batch = self.batch, []
        if pages:
            self.sending.append(self.lock.run(threads.deferToThread, self.post, pages))

    def post(self, pages):
        body = gzip.compress(json.dumps(pages).encode(), 3)
        headers = {"Authorization": "Bearer " + self.token, "Content-Type": "application/json", "Content-Encoding": "gzip",
                   "User-Agent": "MySearchBot/1.0"}
        for attempt in range(1, 7):  # a busy ingest (503) or a proxy timeout (524) is waited out
            try:
                with urllib.request.urlopen(urllib.request.Request(self.ingest + "/api/ingest", data=body, headers=headers), timeout=120):
                    self.sent += len(pages)
                    self.logger.info("%d pages sent to the ingest (%d so far)", len(pages), self.sent)
                    return
            except urllib.error.HTTPError as error:
                self.logger.warning("attempt %d: the ingest answered HTTP %d", attempt, error.code)
                if error.code in (400, 401):
                    break
            except OSError as error:
                self.logger.warning("attempt %d: the ingest could not be reached: %s", attempt, error)
            time.sleep(10 * attempt)
        self.lost += len(pages)

    def finish(self, spider, reason):
        self.flush()
        done = defer.DeferredList(self.sending, consumeErrors=True)
        done.addCallback(lambda _: self.logger.info("finished (%s): %d pages sent, %d not sent, %d sites", reason, self.sent, self.lost, len(self.asked)))
        return done
