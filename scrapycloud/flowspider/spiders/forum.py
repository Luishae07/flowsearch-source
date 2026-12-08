"""Reads Discourse forums on Scrapy Cloud with the Flowsearch forum crawler that already exists in Go (cmd/lemmycrawl,
built as a single program and shipped inside this package). Scrapy only starts it and passes its output to the job log.

Job arguments: ingest (address of the ingest), token (or the setting MYSEARCH_TOKEN), minutes, workers, hostminutes."""
import os
import pkgutil
import random
import subprocess
import tempfile

import scrapy
from twisted.internet import threads


class ForumSpider(scrapy.Spider):
    name = "forum"

    def __init__(self, ingest="", token="", minutes=48, workers=96, hostminutes=10, **kwargs):
        super().__init__(**kwargs)
        self.ingest, self.token = ingest.rstrip("/"), token
        self.minutes, self.workers, self.hostminutes = int(minutes), int(workers), int(hostminutes)

    async def start(self):
        for request in self.start_requests():
            yield request

    def start_requests(self):
        # one empty request, only so that the engine calls run()
        yield scrapy.Request("data:,", self.run, dont_filter=True)

    def run(self, response):
        token = self.token or self.settings.get("MYSEARCH_TOKEN", "")
        if not self.ingest or not token:
            raise ValueError("the job needs the arguments ingest and token")
        # a callback has to give back a list (here an empty one), not the None that crawl returns
        return threads.deferToThread(self.crawl, token).addCallback(lambda _: [])

    def crawl(self, token):
        folder = tempfile.mkdtemp(prefix="forum-")
        program, forums = os.path.join(folder, "lemmycrawl"), os.path.join(folder, "discourse.txt")
        with open(program, "wb") as f:
            f.write(pkgutil.get_data("flowspider", "lemmycrawl.bin"))
        os.chmod(program, 0o700)
        hosts = pkgutil.get_data("flowspider", "discourse.txt").decode().split()
        random.shuffle(hosts)  # a job lasts under an hour: every job begins with different forums
        with open(forums, "w") as f:
            f.write("\n".join(hosts))
        command = [program, "-plain", "-discourse", forums, "-per", "0", "-browsers", str(self.workers), "-minutes", str(self.minutes),
                   "-hostminutes", str(self.hostminutes), "-remote", self.ingest]
        environment = dict(os.environ, MYSEARCH_TOKEN=token, FLOWSEARCH_DATA_DIR=folder, FLOWSEARCH_SECRETS_DIR=folder)
        self.logger.info("%d Discourse forums, %d at a time, for %d minutes", len(hosts), self.workers, self.minutes)
        with subprocess.Popen(command, env=environment, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace") as process:
            for line in process.stdout:
                self.logger.info(line.rstrip())
        self.logger.info("the forum crawler ended with code %d", process.returncode)
        # then Lemmy: the newest posts of the servers built into the program, until it meets ones that are known already
        lemmy = [program, "-plain", "-new", "-n", "100000", "-per", "200", "-browsers", "24", "-minutes", "8", "-hostminutes", "3",
                 "-remote", self.ingest]
        self.logger.info("Lemmy, for at most 8 minutes")
        with subprocess.Popen(lemmy, env=environment, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace") as process:
            for line in process.stdout:
                self.logger.info(line.rstrip())
        self.logger.info("the Lemmy crawl ended with code %d", process.returncode)
        # then Lemmy's history: without -new the servers are read from their best posts of all time downwards, and only
        # what the ingest does not have is taken
        history = [program, "-plain", "-n", "10000000", "-per", "0", "-browsers", "24", "-minutes", "10", "-hostminutes", "10",
                   "-remote", self.ingest]
        self.logger.info("Lemmy history, for at most 10 minutes")
        with subprocess.Popen(history, env=environment, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace") as process:
            for line in process.stdout:
                self.logger.info(line.rstrip())
        self.logger.info("the Lemmy history ended with code %d", process.returncode)
