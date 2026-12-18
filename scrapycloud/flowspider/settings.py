BOT_NAME = "flowspider"
SPIDER_MODULES = ["flowspider.spiders"]
NEWSPIDER_MODULE = "flowspider.spiders"

USER_AGENT = "Mozilla/5.0 (compatible; MySearchBot/1.0; +https://flowsearch.org)"
ROBOTSTXT_OBEY = True
ROBOTSTXT_USER_AGENT = "MySearchBot"

# many sites at once, each of them politely: one request after the other
CONCURRENT_REQUESTS = 64
CONCURRENT_REQUESTS_PER_DOMAIN = 1
DOWNLOAD_DELAY = 0.7
DOWNLOAD_TIMEOUT = 15
DOWNLOAD_MAXSIZE = 2 * 1024 * 1024
DOWNLOAD_WARNSIZE = 0
RETRY_ENABLED = False
REDIRECT_MAX_TIMES = 5
COOKIES_ENABLED = False
DEPTH_LIMIT = 0

# Scrapy Cloud keeps the waiting requests on disk. The default queue opens one file per website, and with thousands of sites at once the job
# ran out of file handles ("Too many open files") and shut down after about 60 pages. This one has a file per priority only.
SCHEDULER_PRIORITY_QUEUE = "scrapy.pqueues.ScrapyPriorityQueue"

# the free Scrapy Cloud unit: little memory, and a job ends after one hour, so it stops by itself shortly before
CLOSESPIDER_TIMEOUT = 55 * 60
MEMUSAGE_ENABLED = True
MEMUSAGE_LIMIT_MB = 450
LOG_LEVEL = "INFO"
