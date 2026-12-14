"""Fetches the totals for flowsearch.org/chart from Cloudflare's analytics and writes them to a file the web server reads.
Counts per hour and per day by answer status, and the common words and sites of refused searches: no addresses, no
whole searches. It only reads; the token never reaches the
web server. Run by flowsearch-botchart.timer."""
import datetime
import json
import os
import re
import urllib.parse
import urllib.request
from zoneinfo import ZoneInfo

OUT = "/media/data/mysearch/botchart/data.json"
BERLIN = ZoneInfo("Europe/Berlin")
PATHS = ["/search", "/api/v1/search", "/api/v1/forums/search"]
TOKEN = open(os.path.join(os.environ.get("CREDENTIALS_DIRECTORY", "/srv/secrets"), "cloudflare_account_token")).read().strip()


def call(url, body=None):
    request = urllib.request.Request("https://api.cloudflare.com/client/v4" + url, data=json.dumps(body).encode() if body else None,
                                     headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"})
    with urllib.request.urlopen(request, timeout=30) as answer:
        return json.load(answer)


ZONE = call("/zones?name=flowsearch.org")["result"][0]["id"]


def groups(filters, dimensions):
    query = ("query($z:String!,$f:ZoneHttpRequestsAdaptiveGroupsFilter_InputObject!){viewer{zones(filter:{zoneTag:$z}){"
             "g:httpRequestsAdaptiveGroups(limit:1000,filter:$f){count dimensions{%s}}}}}") % dimensions
    answer = call("/graphql", {"query": query, "variables": {"z": ZONE, "f": dict(filters, requestSource="eyeball", clientRequestPath_in=PATHS)}})
    if answer.get("errors"):
        raise RuntimeError(answer["errors"][0]["message"][:200])
    return answer["data"]["viewer"]["zones"][0]["g"]


def add(row, status, count):
    # 302 is Cloudflare sending the two worst bot networks to the grass page (since 2026-12-04): no search results
    row["g" if status == 302 else "b" if status == 403 else "a" if status < 400 else "e"] += count


now = datetime.datetime.now(datetime.timezone.utc)
start = now.replace(minute=0, second=0, microsecond=0) - datetime.timedelta(hours=22)
stamp = "%Y-%m-%dT%H:%M:%SZ"
hours = {int((start + datetime.timedelta(hours=i)).timestamp()): {"b": 0, "g": 0, "e": 0, "a": 0} for i in range(23)}
for g in groups({"datetime_geq": start.strftime(stamp), "datetime_lt": now.strftime(stamp)}, "datetimeHour edgeResponseStatus"):
    at = int(datetime.datetime.strptime(g["dimensions"]["datetimeHour"], stamp).replace(tzinfo=datetime.timezone.utc).timestamp())
    if at in hours:
        add(hours[at], g["dimensions"]["edgeResponseStatus"], g["count"])

try:
    old = json.load(open(OUT))
except (OSError, ValueError):
    old = {}
days = old.get("days", {})  # kept here for longer than Cloudflare keeps them
for back in range(0, 9):
    day = str(now.date() - datetime.timedelta(days=back))
    if back > 1 and day in days:
        continue  # a finished day does not change any more
    try:
        found = groups({"date": day}, "edgeResponseStatus")
    except RuntimeError:
        continue
    if found:
        row = {"b": 0, "g": 0, "e": 0, "a": 0}
        for g in found:
            add(row, g["dimensions"]["edgeResponseStatus"], g["count"])
        days[day] = row

NAMES = {"danny", "jones", "lior", "steinberg"}  # words that look like parts of a person's name are not shown
FILLER = {"site", "com", "org", "net", "edu", "www", "http", "https", "the", "and", "for", "with"}


def what_bots_ask():
    """Common words and sites in the latest refused searches. A word or site is only counted if many different addresses
    asked for it; whole searches and addresses are never written out."""
    query = ('{viewer{zones(filter:{zoneTag:"%s"}){e:firewallEventsAdaptive(limit:10000,orderBy:[datetime_DESC],filter:{datetime_geq:"%s",'
             'datetime_leq:"%s",clientRequestPath:"/search",action_in:["block","managed_challenge"]}){clientIP clientRequestQuery}}}}'
             ) % (ZONE, (now - datetime.timedelta(hours=3)).strftime(stamp), now.strftime(stamp))
    answer = call("/graphql", {"query": query})
    if answer.get("errors"):
        raise RuntimeError(answer["errors"][0]["message"][:200])
    words, sites, total, with_site = {}, {}, 0, 0
    for event in answer["data"]["viewer"]["zones"][0]["e"]:
        text = urllib.parse.parse_qs(event["clientRequestQuery"].lstrip("?")).get("q", [""])[0].strip().lower()
        if not text:
            continue
        total += 1
        with_site += "site:" in text
        for host in re.findall(r"site:([a-z0-9.-]+\.[a-z]{2,})", text):
            sites.setdefault(host, set()).add(event["clientIP"])
        for word in re.findall(r"[a-z]{3,}", re.sub(r"site:\S+", " ", text)):
            if word not in NAMES and word not in FILLER:
                words.setdefault(word, set()).add(event["clientIP"])

    def top(found, least, count):
        rows = sorted(((len(v), k) for k, v in found.items() if len(v) >= least), reverse=True)[:count]
        return [{"w": k, "n": n} for n, k in rows]

    return {"total": total, "site": with_site, "words": top(words, 50, 12), "sites": top(sites, 25, 8)}


try:
    what = what_bots_ask()
    if what["total"] < 500:  # a quiet time: keep what was seen in the last wave
        what = old.get("what") or what
except (RuntimeError, OSError, ValueError, KeyError):
    what = old.get("what")

def good_bots():
    """The leaderboard: requests of the last 24 hours by bots that Cloudflare has verified, added up by the bot's name.
    No addresses. All pages, not only search."""
    query = ("query($z:String!,$f:ZoneHttpRequestsAdaptiveGroupsFilter_InputObject!){viewer{zones(filter:{zoneTag:$z}){"
             "g:httpRequestsAdaptiveGroups(limit:9000,filter:$f,orderBy:[count_DESC]){count dimensions{userAgent}}}}}")
    answer = call("/graphql", {"query": query, "variables": {"z": ZONE, "f": {
        "datetime_geq": (now - datetime.timedelta(hours=23, minutes=55)).strftime(stamp), "datetime_lt": now.strftime(stamp),
        "requestSource": "eyeball", "verifiedBotCategory_neq": ""}}})
    if answer.get("errors"):
        raise RuntimeError(answer["errors"][0]["message"][:200])
    found = {}
    for g in answer["data"]["viewer"]["zones"][0]["g"]:
        agent = g["dimensions"]["userAgent"]
        m = re.search(r"([A-Za-z][A-Za-z0-9._-]*(?:[Bb]ot|[Ss]pider|[Cc]rawler|externalhit|webindexer|InspectionTool)[A-Za-z0-9._-]*)", agent)
        if m:  # a verified visitor without a bot's name (an ordinary-looking browser) is left out
            found[m.group(1)] = found.get(m.group(1), 0) + g["count"]
    return [{"w": k, "n": n} for k, n in sorted(found.items(), key=lambda kv: -kv[1])[:15]]


try:
    good = good_bots()
except (RuntimeError, OSError, ValueError, KeyError):
    good = old.get("good")

def crawler_addresses():
    """The addresses our own crawler really came from, for the "was it us?" box on /bots: only deliveries that were
    accepted, and those need our secret key, so nobody else gets onto this list."""
    query = ("query($z:String!,$f:ZoneHttpRequestsAdaptiveGroupsFilter_InputObject!){viewer{zones(filter:{zoneTag:$z}){"
             "g:httpRequestsAdaptiveGroups(limit:5000,filter:$f){count dimensions{clientIP}}}}}")
    answer = call("/graphql", {"query": query, "variables": {"z": ZONE, "f": {
        "datetime_geq": (now - datetime.timedelta(hours=23)).strftime(stamp), "datetime_lt": now.strftime(stamp), "requestSource": "eyeball",
        "clientRequestPath_in": ["/api/forum/posts", "/api/forum/known", "/api/ingest", "/api/trackjob"],
        "clientRequestHTTPMethodName": "POST", "edgeResponseStatus": 200}}})
    if answer.get("errors"):
        raise RuntimeError(answer["errors"][0]["message"][:200])
    path = os.path.join(os.path.dirname(OUT), "crawler.json")
    try:
        past = json.load(open(path))
    except (OSError, ValueError):
        past = {}
    t = int(now.timestamp())
    for g in answer["data"]["viewer"]["zones"][0]["g"]:
        past.setdefault(g["dimensions"]["clientIP"], {"first": t})["last"] = t
    past = {k: v for k, v in past.items() if t - v["last"] < 90 * 86400}
    with open(path + ".new", "w") as f:
        json.dump(past, f)
    os.chmod(path + ".new", 0o644)
    os.replace(path + ".new", path)


try:
    crawler_addresses()
except (RuntimeError, OSError, ValueError, KeyError) as e:
    print("crawler addresses:", e)

data = {"updated": int(now.timestamp()), "good": good, "what": what, "hours": [dict(v, t=k) for k, v in sorted(hours.items())], "days": dict(sorted(days.items())[-60:])}
with open(OUT + ".new", "w") as f:
    json.dump(data, f)
os.chmod(OUT + ".new", 0o644)
os.replace(OUT + ".new", OUT)
print("written:", len(data["hours"]), "hours,", len(data["days"]), "days, at", datetime.datetime.now(BERLIN).strftime("%H:%M"))
