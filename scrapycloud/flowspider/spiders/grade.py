"""Privacy grades: reads the front page of each website and reports which hosts its code names for scripts, pictures,
frames, style sheets and early connections, plus addresses written inside its own scripts. Flowsearch matches them
against its tracker lists. No browser: what a script adds later is not seen.

Job arguments: sites (one a line), report (the address that takes the result), token."""
import json
import re
import urllib.request
from urllib.parse import urlsplit

import scrapy
from scrapy import signals
from twisted.internet import threads

# the places in a page that make a browser fetch something
SOURCES = ("script::attr(src)", "img::attr(src)", "img::attr(data-src)", "iframe::attr(src)", "iframe::attr(data-src)", "source::attr(src)",
           "video::attr(src)", "audio::attr(src)", "embed::attr(src)", "object::attr(data)",
           'link[rel~="stylesheet"]::attr(href)', 'link[rel~="preload"]::attr(href)', 'link[rel~="preconnect"]::attr(href)',
           'link[rel~="dns-prefetch"]::attr(href)', 'link[rel~="modulepreload"]::attr(href)')


class GradeSpider(scrapy.Spider):
    name = "grade"
    custom_settings = {"CLOSESPIDER_TIMEOUT": 10 * 60, "CONCURRENT_REQUESTS": 32}

    def __init__(self, sites="", report="", token="", **kwargs):
        super().__init__(**kwargs)
        self.sites = [s.strip() for s in sites.splitlines() if s.strip()]
        self.report, self.token = report, token
        self.found = []

    @classmethod
    def from_crawler(cls, crawler, *args, **kwargs):
        spider = super().from_crawler(crawler, *args, **kwargs)
        crawler.signals.connect(spider.finish, signal=signals.spider_closed)
        return spider

    async def start(self):
        for request in self.start_requests():
            yield request

    def start_requests(self):
        for site in self.sites:
            yield scrapy.Request("https://" + site, self.parse, cb_kwargs={"site": site}, dont_filter=True)

    def parse(self, response, site):
        if not isinstance(response, scrapy.http.HtmlResponse):
            return
        addresses = [a for source in SOURCES for a in response.css(source).getall()]
        addresses += response.css("img::attr(srcset), source::attr(srcset)").re(r"(?:https?:)?//[^\s,]+")
        for script in response.css("script:not([src])::text").getall():
            if "ld+json" not in script[:100]:  # loader code names what it fetches, often with escaped slashes
                addresses += re.findall(r"(?:https?:)?//[a-z0-9.-]+\.[a-z]{2,}/[^\"'\s<>)]*", script.replace("\\/", "/"), re.I)
        hosts = set()
        for address in addresses:
            try:
                host = urlsplit(response.urljoin(address.strip())).hostname
            except ValueError:
                continue
            if host:
                hosts.add(host.lower())
        self.found.append({"site": site, "hosts": sorted(hosts)[:300]})

    def finish(self, spider, reason):
        if not self.found:
            self.logger.info("no front page could be read")
            return None
        return threads.deferToThread(self.send)

    def send(self):
        request = urllib.request.Request(self.report, data=json.dumps(self.found).encode(),
                                         headers={"Authorization": "Bearer " + self.token, "Content-Type": "application/json", "User-Agent": "MySearchBot/1.0"})
        with urllib.request.urlopen(request, timeout=120) as r:
            self.logger.info("%d of %d sites reported: %s", len(self.found), len(self.sites), r.read(200))
