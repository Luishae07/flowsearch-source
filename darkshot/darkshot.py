"""One screenshot of a web page in dark mode, as JPEG XL: python3 -I darkshot.py https://example.org/ > shot.jxl

Headless Firefox (through geckodriver) asks for the dark colour scheme. Cookie banners are refused or hidden with the
lists below; nothing is ever accepted. A page that shows a bot check is left alone: the picture the page offers for
previews (og:image) is used instead, if it can be had. Whatever the source,
the result is JPEG XL, at most 720 pixels wide. robots.txt is respected. Run it only through darkshot.sh, which locks it down."""
import base64
import concurrent.futures
import html.parser
import ipaddress
import json
import os
import re
import socket
import subprocess
import sys
import time
import urllib.parse
import urllib.request
import urllib.robotparser

AGENT = "Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0 FlowsearchShot/1.0 (+https://flowsearch.org/bots)"
LANGUAGES = "en-US, en"
# the screenshots for the German pages: Swiss exit, German language, and a name of their own (still "FlowsearchShot", so
# a site's rules for it hold here too)
if os.environ.get("DARKSHOT_PLACE") == "de":
    AGENT = AGENT.replace("FlowsearchShot/1.0", "FlowsearchShot-CH/1.0")
    LANGUAGES = "de-DE, de, en"
if os.environ.get("DARKSHOT_PLACE", "").startswith("grade"):  # the privacy grades have their own name (both exits)
    AGENT = AGENT.replace("FlowsearchShot/1.0", "FlowsearchTrackerSniffer/1.0")
    if os.environ.get("DARKSHOT_PLACE") == "grade-eu":  # the Polish one: "Weszyciel" is Polish for sniffer
        AGENT = AGENT.replace("FlowsearchTrackerSniffer/1.0 (+", "FlowsearchTrackerSniffer-PL/1.0 (Weszyciel; Pierogi-powered; +")

# buttons that refuse, by their exact text (never an "accept" button)
REFUSE_TEXTS = ["reject all", "reject", "decline", "decline all", "refuse all", "only necessary", "necessary only",
                "use necessary cookies only", "only essential cookies", "no thanks, only essential cookies",
                "continue without accepting", "alle ablehnen", "ablehnen", "nur notwendige", "nur erforderliche",
                "nur essenzielle cookies", "ohne einwilligung fortfahren", "tout refuser", "continuer sans accepter",
                "rechazar todo", "rifiuta tutto", "alles weigeren"]
REFUSE_IDS = ["#onetrust-reject-all-handler", "#CybotCookiebotDialogBodyButtonDecline", ".cc-deny", "#didomi-notice-disagree-button",
              ".cky-btn-reject", "#cmplz-deny", ".cmplz-deny"]
# banners that are simply hidden when there was no button to refuse them
HIDE = ["#onetrust-consent-sdk", "#CybotCookiebotDialog", "#usercentrics-root", "#usercentrics-cmp-ui", ".cc-window",
        "#didomi-host", ".cky-consent-container", "#cmplz-cookiebanner-container", "#cookie-banner", ".cookie-banner",
        "#cookie-notice", ".cookie-notice", "#cookieConsent", ".cookie-consent", "[id^=sp_message_container]",
        ".qc-cmp2-container", "#BorlabsCookieBox", "#truste-consent-track"]
CHECK_PHRASES = ["just a moment", "attention required", "verify you are human", "verifying you are human", "are you a robot",
                 "unusual traffic", "performing security verification", "sorry, you have been blocked", "solve this captcha",
                 "checking your browser"]

ERROR_PHRASES = ["too many requests", "error 429", "429 error", "rate limit exceeded", "rate limited", "403 forbidden", "access denied",
                 "502 bad gateway", "503 service", "504 gateway", "error 1015", "request blocked"]

CLEAN_JS ="""const [texts, ids, hide] = arguments; let refused = 0, hidden = 0;
for (const s of ids) { const e = document.querySelector(s); if (e) { e.click(); refused++; break; } }
if (!refused) for (const e of document.querySelectorAll('button, a[role=button], input[type=button]')) {
  const t = (e.innerText || e.value || '').trim().toLowerCase();
  if (!texts.includes(t)) continue;
  const box = e.closest('[id*=cookie i], [class*=cookie i], [id*=consent i], [class*=consent i], [role=dialog]');
  if (box) { e.click(); refused++; break; }
}
for (const s of hide) for (const e of document.querySelectorAll(s)) { e.style.setProperty('display', 'none', 'important'); hidden++; }
return [refused, hidden];"""

LOOK_JS = """return [document.title, (document.body ? document.body.innerText : '').slice(0, 4000),
  !!document.querySelector('iframe[src*="challenges.cloudflare.com"], iframe[src*="recaptcha"], iframe[src*="hcaptcha"], #challenge-form')];"""

# pages must not reach this machine or the home network through the browser
PAC = """function FindProxyForURL(url, host) {
  var ip = dnsResolve(host) || "";
  if (isPlainHostName(host) || host.indexOf(":") >= 0 || /^(127\\.|10\\.|0\\.|192\\.168\\.|169\\.254\\.|172\\.(1[6-9]|2[0-9]|3[01])\\.)/.test(ip) || ip == "")
    return "PROXY 127.0.0.1:9";
  return "DIRECT";
}"""


def say(text):
    print(text, file=sys.stderr, flush=True)


def shows_ip(text):
    """True if the text holds an IP address (a page like that could even show the address of this server)."""
    for found in re.findall(r"(?<![\w.])(?:\d{1,3}\.){3}\d{1,3}(?![\w]|\.\d)|(?<![\w:])[0-9a-fA-F]{0,4}(?::[0-9a-fA-F]{0,4}){2,7}(?![\w:])", text):
        try:
            ipaddress.ip_address(found)
        except ValueError:
            continue
        if "." in found or len(found) >= 10:
            return True
    return False


def shows_mine(text):
    """True if the text shows this home connection's address. Other addresses (server lists, and the VPN's own) are
    fine. If the address could not be looked up, any address counts, to be safe."""
    mine = []
    for word in os.environ.get("DARKSHOT_MINE", "").split():
        try:
            mine.append(ipaddress.ip_address(word))
        except ValueError:
            pass
    if not any(a.version == 4 for a in mine):
        return shows_ip(text)
    # IPv6: the whole home network (the first half of the address) is ours
    nets = [ipaddress.ip_network("%s/%d" % (a, 32 if a.version == 4 else 64), strict=False) for a in mine]
    for found in re.findall(r"(?<![\d.])(?:\d{1,3}\.){3}\d{1,3}(?!\.?\d)|(?<![\w:])[0-9a-fA-F]{0,4}(?::[0-9a-fA-F]{0,4}){2,7}(?![\w:])", text):
        try:
            address = ipaddress.ip_address(found)
        except ValueError:
            continue
        if any(address in n for n in nets):
            return True
    return False


def public(url):
    parts = urllib.parse.urlsplit(url)
    if parts.scheme not in ("http", "https") or not parts.hostname:
        return False
    try:
        return all(ipaddress.ip_address(a[4][0]).is_global for a in socket.getaddrinfo(parts.hostname, None))
    except (OSError, ValueError):
        return False


class PublicOnly(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if not public(newurl):  # a redirect must not lead to this machine or the home network
            raise urllib.error.URLError("redirect to an address that is not public")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


web = urllib.request.build_opener(PublicOnly)


def get(url, limit=8 << 20):
    with web.open(urllib.request.Request(url, headers={"User-Agent": AGENT, "Accept-Language": LANGUAGES.replace(" ", "")}), timeout=20) as answer:
        return answer.read(limit)


class Meta(html.parser.HTMLParser):
    image = ""

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag == "meta" and not self.image and (a.get("property") or a.get("name") or "").lower() in ("og:image", "twitter:image"):
            self.image = a.get("content") or ""


def own_picture(url):
    """The picture the page itself offers for previews (og:image), or None. A page that refuses us gives none."""
    page = Meta()
    page.feed(get(url, 1 << 20).decode("utf-8", "replace"))
    if not page.image:
        return None
    where = urllib.parse.urljoin(url, page.image)
    if not public(where) or not allowed(where):
        return None
    data = get(where)
    if data.startswith((b"\x89PNG", b"\xff\xd8\xff", b"GIF8")) or (data[:4] == b"RIFF" and data[8:12] == b"WEBP"):
        return data
    return None


def robots_allows(text, name, target):
    """RFC 9309: the group with our name, else the "*" group; the longest matching rule decides, "allow" wins a tie.
    (Python's own robotparser reads "Disallow: /?" as "Disallow: /" and so shut out whole websites.)"""
    groups, agents, fresh = {}, [], True
    for line in text.splitlines():
        key, colon, value = line.split("#")[0].partition(":")
        key, value = key.strip().lower(), value.strip()
        if not colon:
            continue
        if key == "user-agent":
            if not fresh:
                agents = []
            agents.append(value.lower())
            groups.setdefault(value.lower(), [])
            fresh = True
        elif key in ("allow", "disallow"):
            fresh = False
            if value:
                for a in agents:
                    groups[a].append((key == "allow", value))
    rules = groups.get(name.lower(), groups.get("*", []))
    best = (0, True)
    for allow, rule in rules:
        pattern = re.escape(rule).replace(r"\*", ".*")
        if pattern.endswith(r"\$"):
            pattern = pattern[:-2] + "$"
        if re.match(pattern, target):
            best = max(best, (len(rule), allow))
    return best[1]


def allowed(url):
    parts = urllib.parse.urlsplit(url)
    try:
        text = get("%s://%s/robots.txt" % (parts.scheme, parts.netloc), 512 << 10).decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code in (404, 410)
    except OSError:
        return False
    target = (parts.path or "/") + ("?" + parts.query if parts.query else "")
    names = ["FlowsearchShot"] + (["FlowsearchTrackerSniffer"] if "TrackerSniffer" in AGENT else [])  # a "no" to either name counts
    return all(robots_allows(text, n, target) for n in names)


OPT_OUT_FILE = "/media/data/mysearch/shot-optout-hosts.txt"  # the same list the web server keeps (shotoptout.go)
NO_WORDS = ("noimageindex", "nosnippet", "none")


def opted_out(url):
    with open(OPT_OUT_FILE) as f:  # no list, no screenshot: a failure here must stop the run
        listed = {line.strip().lower().removeprefix("www.") for line in f if line.strip()}
    labels = (urllib.parse.urlsplit(url).hostname or "").lower().removeprefix("www.").split(".")
    return any(".".join(labels[i:]) in listed for i in range(len(labels)))


def no_word(text):
    """The first word in a robots header or meta tag that forbids a picture, or None."""
    words = [w for w in re.split(r"[,;:\s]+", text.lower()) if w]
    i = 0
    while i < len(words):
        if words[i] == "max-image-preview":  # its value "none" forbids a preview, any other value forbids nothing
            if words[i + 1:i + 2] == ["none"]:
                return "max-image-preview:none"
            i += 2
            continue
        if words[i] in NO_WORDS:
            return words[i]
        i += 1
    return None


class Robots(html.parser.HTMLParser):
    said = ""

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag == "meta" and (a.get("name") or "").lower() in ("robots", "googlebot", "googlebot-image", "bingbot", "flowsearchshot"):
            self.said += "," + (a.get("content") or "")


def asked_not_to(url):
    """Looks at the page's own answer before any browser opens it. Returns "refused" for a wall, "" if nothing speaks
    against a picture, and ends the run if the site says no."""
    try:
        with web.open(urllib.request.Request(url, headers={"User-Agent": AGENT, "Accept-Language": LANGUAGES.replace(" ", "")}), timeout=20) as answer:
            final, headers, body = answer.geturl(), answer.headers, answer.read(256 << 10)
    except urllib.error.HTTPError as e:
        if e.code == 403:
            return "refused"
        sys.exit("the site answered %d: no picture" % e.code)
    if final != url and (opted_out(final) or not allowed(final)):
        sys.exit("the page leads to one that must not be photographed")
    page = Robots()
    page.feed(body.decode("utf-8", "replace"))
    word = no_word(",".join(headers.get_all("X-Robots-Tag") or [])) or no_word(page.said)
    if word:
        sys.exit("the site says " + word + ": no picture")
    return ""


UBLOCK = "/media/data/mysearch/darkshots/addons/ublock.xpi"  # uBlock Origin, from addons.mozilla.org
UBLOCK_LISTS = ["user-filters", "ublock-filters", "ublock-badware", "ublock-privacy", "ublock-quick-fixes", "ublock-unbreak",
                "easylist", "easyprivacy", "urlhaus-1", "plowe-0", "fanboy-cookiemonster", "ublock-cookies-easylist"]


def ublock_settings():
    """Turns the cookie-notice lists on, through Firefox's managed storage in the browser's throwaway home."""
    folder = os.path.join(os.environ["HOME"], ".mozilla", "managed-storage")
    os.makedirs(folder, exist_ok=True)
    with open(os.path.join(folder, "uBlock0@raymondhill.net.json"), "w") as f:
        json.dump({"name": "uBlock0@raymondhill.net", "description": "darkshot", "type": "storage",
                   # grading counts what is blocked, so without the extra cookie-notice lists
                   "data": {"toOverwrite": {"filterLists": [x for x in UBLOCK_LISTS if not (GRADE and "cookie" in x)]}}}, f)


class Browser:
    """A Firefox that stays running for several screenshots. Sites are kept apart (first-party isolation, no service
    workers, cookies removed after each page), and it is replaced by a fresh one after MOST pages or any failure."""
    MOST = 25
    driver = session = None
    used = 0

    def wd(self, method, path, body=None):
        request = urllib.request.Request(self.base + path, data=json.dumps(body).encode() if body is not None else None,
                                         method=method, headers={"Content-Type": "application/json"})
        with self.opener.open(request, timeout=60) as answer:
            return json.load(answer)["value"]

    def start(self):
        if self.session and self.used < self.MOST * (6 if GRADE else 1):
            return "/session/" + self.session
        self.close()
        ublock_settings()
        with socket.socket() as s:
            s.bind(("127.0.0.1", 0))
            port = s.getsockname()[1]
        # grading looks into the browser itself to see what uBlock stopped, which Firefox only allows when asked for
        self.driver = subprocess.Popen(["geckodriver", "--port", str(port)] + (["--allow-system-access"] if GRADE else []),stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        self.base = "http://127.0.0.1:%d" % port
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        for _ in range(100):
            try:
                self.wd("GET", "/status")
                break
            except OSError:
                time.sleep(0.1)
        prefs = {"intl.accept_languages": LANGUAGES,"layout.css.prefers-color-scheme.content-override": 0, "general.useragent.override": AGENT,
                 "network.proxy.type": 2, "network.proxy.autoconfig_url": "data:application/x-ns-proxy-autoconfig," + urllib.parse.quote(PAC),
                 "network.proxy.allow_hijacking_localhost": True, "media.autoplay.default": 5, "media.volume_scale": "0.0",
                 "browser.download.folderList": 2, "media.peerconnection.enabled": False,
                 "privacy.firstparty.isolate": True, "dom.serviceWorkers.enabled": False}
        self.session = self.wd("POST", "/session", {"capabilities": {"alwaysMatch": {"pageLoadStrategy": "none","moz:firefoxOptions": {
            "binary": "/usr/lib/firefox-esr/firefox-esr", "args": ["-headless", "--width=1280", "--height=800"], "prefs": prefs}}}})["sessionId"]
        s = "/session/" + self.session
        self.wd("POST", s + "/timeouts", {"pageLoad": 25000, "script": 10000})
        say("add-on: " + self.wd("POST", s + "/moz/addon/install", {"path": UBLOCK, "temporary": False}))
        time.sleep(8 if GRADE else 3)  # a fresh browser: uBlock first has to load its lists
        if GRADE:
            chrome(s, WATCH_JS)  # from now on every request uBlock stops is written down
        self.used = 0
        return s

    def leave(self):
        """After a page: its cookies go, and nothing of it keeps running."""
        if not self.session:
            return
        s = "/session/" + self.session
        try:
            self.wd("DELETE", s + "/cookie")
            self.wd("POST", s + "/url", {"url": "about:blank"})
        except (OSError, KeyError, ValueError):
            self.close()

    def close(self):
        if self.session:
            try:
                self.wd("DELETE", "/session/" + self.session)
            except (OSError, KeyError, ValueError):
                pass
        if self.driver:
            self.driver.kill()
            self.driver.wait()
        self.driver = self.session = None


FOX = Browser()


def run(s, script, *args):
    return FOX.wd("POST", s + "/execute/sync", {"script": script, "args": list(args)})


def photograph(s):
    """The page in the current tab: (png or None, why). Ends with SystemExit if it must not be photographed."""
    final = FOX.wd("GET", s + "/url")
    if not public(final) or opted_out(final) or not allowed(final):
        sys.exit("the page led to one that must not be photographed")
    said = run(s, "return [...document.querySelectorAll('meta[name=robots i], meta[name=googlebot i]')].map(m => m.content).join(',')")
    if no_word(said):
        sys.exit("the site says " + no_word(said) + ": no picture")
    title, text, frame = run(s, LOOK_JS)
    seen = (title + " " + text).lower()
    if len(text) < 1500 and any(p in seen for p in ERROR_PHRASES):
        sys.exit("the page shows an error: no picture")
    if len(text) < 1500 and (frame or any(p in seen for p in CHECK_PHRASES)):
        return None, "bot check"
    refused, hidden = run(s, CLEAN_JS, REFUSE_TEXTS, REFUSE_IDS, HIDE)
    time.sleep(0.7)
    say("cookie banner: %d refused, %d hidden" % (refused, hidden))
    if shows_mine(run(s, "return document.title + ' ' + (document.body ? document.body.innerText : '')")):
        sys.exit("the page shows an IP address: no picture")  # ours
    return base64.b64decode(FOX.wd("GET", s + "/screenshot")), "dark browser"


GRADE = os.environ.get("DARKSHOT_PLACE", "").startswith("grade")  # privacy grades: no picture, only what uBlock blocks

# runs inside Firefox itself: notes every request that an add-on (here only uBlock Origin) stopped
WATCH_JS = """if (!window.__fsWatch) {
  window.__fsBlocked = new Map();  // channelId -> channel: whether it was stopped is looked at afterwards
  window.__fsWatch = {observe(subject) { try {
    const c = subject.QueryInterface(Ci.nsIHttpChannel);
    window.__fsBlocked.set(c.channelId, c);
  } catch (e) {} }};
  for (const t of ['http-on-opening-request', 'http-on-modify-request', 'http-on-stop-request', 'http-on-failed-opening-request']) Services.obs.addObserver(window.__fsWatch, t);
}"""

# the requests of one tab (by the browser's number for it): which were stopped; they are forgotten afterwards
STOPPED_JS = """const out = []; let total = 0;
for (const [id, c] of [...window.__fsBlocked]) { try {
  if (c.loadInfo.browsingContext?.top?.browserId !== arguments[0]) continue;
  window.__fsBlocked.delete(id); total++;
  // only what the add-on itself stopped: a request cancelled because the page reloaded has the same error code
  let byAddon = c.loadInfo.requestBlockingReason === Ci.nsILoadInfo.BLOCKING_REASON_EXTENSION_WEBREQUEST;
  if (!byAddon) try { byAddon = !!c.QueryInterface(Ci.nsIPropertyBag).getProperty('cancelledByExtension'); } catch (e) {}
  if (byAddon) out.push(c.URI.spec);
} catch (e) {} }
return [out, total];"""


def chrome(s, script, *args):
    """Runs a script in the browser's own context (not in the page)."""
    FOX.wd("POST", s + "/moz/context", {"context": "chrome"})
    try:
        return run(s, script, *args)
    finally:
        FOX.wd("POST", s + "/moz/context", {"context": "content"})


# the hosts the page's code names, fired or not: ad networks often show a robot nothing, but their code is still there
NAMED_JS = r"""const urls = [...document.querySelectorAll('script[src], iframe[src], iframe[data-src], img[data-src], link[rel~=preconnect], link[rel~=dns-prefetch], link[rel~=preload]')]
  .map(e => e.getAttribute('data-src') || e.src || e.href);
for (const t of document.querySelectorAll('script:not([src])')) if (!/json/.test(t.type)) urls.push(...(t.textContent.replace(/\\\//g, '/').match(/(?:https?:)?\/\/[a-z0-9.-]+\.[a-z]{2,}\/[^"'`\s<>()\\]*/gi) || []));
return [...new Set(urls.map(u => { try { return u ? new URL(u, location.href).href.slice(0, 600) : '' } catch (e) { return '' } }))].filter(u => u.startsWith('http')).slice(0, 600);"""


def inspect(s, number):
    """What uBlock Origin blocked on the page in the current tab, as JSON. A bot check or error page is not graded."""
    final = FOX.wd("GET", s + "/url")
    if not public(final) or not allowed(final):
        sys.exit("the page led to one that must not be visited")
    title, text, frame = run(s, LOOK_JS)
    seen = (title + " " + text).lower()
    if len(text) < 1500 and (frame or any(p in seen for p in CHECK_PHRASES + ERROR_PHRASES)):
        sys.exit("the page shows a bot check or an error: no grade")
    stopped, total = chrome(s, STOPPED_JS, number)
    say("requests: %d seen, %d blocked" % (total, len(stopped)))
    hosts = sorted({urllib.parse.urlsplit(u).hostname or "" for u in stopped} - {""})
    code = run(s, NAMED_JS)
    named = sorted({urllib.parse.urlsplit(u).hostname or "" for u in code} - {""})
    return json.dumps({"blocked": len(stopped), "seen": total, "hosts": hosts[:200], "named": named[:300],
                       "urls": sorted({u[:600] for u in stopped})[:200], "codeurls": code}).encode(), "looked"


def grade_check(url):
    if not public(url):
        sys.exit("not a public web address")
    if not allowed(url):
        sys.exit("robots.txt does not allow the visit")
    return ""


# the sniffer says yes to cookie banners, to see what a visitor who agrees gets (the screenshot browser never does)
ACCEPT_TEXTS = ["accept all", "accept all cookies", "accept", "accept cookies", "accept and close", "accept & close", "i accept", "agree", "i agree", "agree and close",
                "allow all", "allow all cookies", "got it", "consent and continue", "consent", "accept and continue", "agree and continue", "accept & continue", "agree & continue", "i consent", "yes, i agree", "alle akzeptieren", "akzeptieren", "alle cookies akzeptieren", "zustimmen", "einverstanden",
                "akzeptieren und weiter", "zustimmen und weiter", "einwilligen und weiter", "einwilligen", "alle einwilligen", "zaakceptuj wszystkie", "zaakceptuj wszystko", "akceptuję", "zgadzam się", "przejdź do serwisu",
                "zezwól na wszystkie", "akceptuj wszystkie", "tout accepter", "accepter et fermer", "aceptar todo", "accetta tutto"]
ACCEPT_JS = """const words = arguments[0];
const ids = ['#onetrust-accept-btn-handler', '#didomi-notice-agree-button', '#CybotCookiebotDialogBodyLevelButtonLevelOptinAllowAll', '.fc-cta-consent', '#L2AGLb',
  '[data-testid=uc-accept-all-button]', 'button.sp_choice_type_11', '.cc-allow', '.cky-btn-accept', '#cmplz-accept', '.cmplz-accept'];
const find = root => {
  for (const s of ids) { const e = root.querySelector(s); if (e) return e; }
  for (const e of root.querySelectorAll('button, [role=button], input[type=button], input[type=submit]')) {
    const t = (e.innerText || e.value || '').trim().toLowerCase().replace(/\\s+/g, ' ');
    if (words.includes(t) && e.getClientRects().length) return e;
  }
  for (const e of root.querySelectorAll('*')) if (e.shadowRoot) { const x = find(e.shadowRoot); if (x) return x; }
};
return find(document) || null;  // the button itself: it gets a real click from the driver (some banners ignore scripted ones)"""
FRAMES_JS = """return [...document.querySelectorAll('iframe')].filter(f => /sp_message|consent|privacy|cmp|cookie/i.test(f.id + ' ' + f.src + ' ' + f.title)).slice(0, 3);"""


def press(s):
    """A real click on the accept button of the current document or frame. True if there was one and it took."""
    button = run(s, ACCEPT_JS, ACCEPT_TEXTS)
    if not button:
        return False
    try:
        FOX.wd("POST", s + "/element/%s/click" % next(iter(button.values())), {})
    except urllib.error.HTTPError as e:
        why = e.read().decode("utf-8", "replace")
        if "discarded" not in why and "no such window" not in why:  # those mean: the banner vanished on the click
            say("accept: the click did not work: " + why[:150])
            return False
    return True


def accept(s):
    """Presses the banner's "accept" button, in the page or in the banner's own frame. True if one was found."""
    try:
        if press(s):
            return True
        frames = run(s, FRAMES_JS)
        for frame in frames:
            try:
                FOX.wd("POST", s + "/frame", {"id": frame})
                found = press(s)
            finally:
                FOX.wd("POST", s + "/frame", {"id": None})
            if found:
                return True
    except (OSError, KeyError, ValueError) as e:
        say("accept: %r %s" % (e, e.read()[:200] if hasattr(e, "read") else ""))
    return False


def grade_tabs(urls):
    """All pages at once, one tab each; a tab is read and closed 4 seconds after its page has arrived, whatever the
    others are still doing. For every address the JSON as bytes, or SystemExit with the reason."""
    results = [SystemExit("browser failed")] * len(urls)
    try:
        s, wd = FOX.start(), FOX.wd
        FOX.used += len(urls)
        home = wd("GET", s + "/window")
        chrome(s, "window.__fsBlocked.clear();")
        open_tabs = {}  # index -> [tab, number, when the page had arrived]
        agreed = {}  # index -> was an "accept" button pressed (an entry means: it has been looked for)
        scrolled = {}  # index -> [steps done, time of the last one]
        for i, url in enumerate(urls):
            tab = wd("POST", s + "/window/new", {"type": "tab"})["handle"]
            wd("POST", s + "/window", {"handle": tab})
            open_tabs[i] = [tab, chrome(s, "return gBrowser.selectedBrowser.browserId;"), 0]
            wd("POST", s + "/url", {"url": url})
        end = time.time() + 40
        while open_tabs:
            late = time.time() > end
            for i in list(open_tabs):
                tab, number, arrived = open_tabs[i]
                try:
                    wd("POST", s + "/window", {"handle": tab})
                    if not arrived and run(s, "return location.href != 'about:blank' && document.readyState != 'loading'"):
                        arrived = open_tabs[i][2] = time.time()
                    waited = time.time() - arrived if arrived else 0
                    if i not in agreed and waited >= 1.5:  # banners can be very late: keep looking for up to 18 seconds
                        if accept(s):
                            agreed[i] = True
                            time.sleep(1.5)  # the choice gets stored, then the page once more: many start their ads only then
                            wd("POST", s + "/url", {"url": urls[i]})
                            arrived = open_tabs[i][2] = time.time()  # now give the trackers time to start
                        elif waited >= 18 or waited >= 6 and not run(s, FRAMES_JS):  # no banner frame in sight: do not wait
                            agreed[i] = False
                            arrived = open_tabs[i][2] = time.time() - 4  # nothing to agree to: read it now
                        if not late:
                            continue
                    # trackers often come late; after "accept" many pages load themselves again, so longer then
                    if not (late or arrived and i in agreed and time.time() - arrived >= (9 if agreed[i] else 4)):
                        continue
                    if not late:  # down the page in steps and back up: many ads only start once they come into view
                        step = scrolled.setdefault(i, [0, 0])
                        if step[0] < 10:
                            if time.time() - step[1] >= .3:
                                run(s, "window.scrollTo(0, arguments[0] * Math.min(document.documentElement.scrollHeight, 20000) / 8)", step[0] + 1 if step[0] < 8 else 0)
                                scrolled[i] = [step[0] + 1, time.time()]
                            continue
                        if time.time() - step[1] < 2:  # what the scrolling started gets a moment
                            continue
                    seen = json.loads(inspect(s, number)[0])
                    seen["accepted"] = agreed.get(i, False)
                    results[i] = json.dumps(seen).encode()
                except SystemExit as e:
                    results[i] = e
                except (OSError, KeyError, ValueError) as e:
                    if not late:
                        continue  # in the middle of loading
                    results[i] = SystemExit("browser failed (%s)" % e)
                del open_tabs[i]
                wd("DELETE", s + "/cookie")
                wd("DELETE", s + "/window")  # this site is done: its tab goes
            time.sleep(0.2)
        wd("POST", s + "/window", {"handle": home})
    except (OSError, KeyError, ValueError) as e:
        say("browser: %s" % e)
        FOX.close()
    return results


def browser_many(urls):
    """The pages loaded side by side, one tab each: for every address (png or None, why), or the reason as SystemExit."""
    results = [(None, "browser failed")] * len(urls)
    broken = False
    try:
        s, wd = FOX.start(), FOX.wd
        FOX.used += len(urls)
        home = wd("GET", s + "/window")
        tabs = []
        for url in urls:
            tab = wd("POST", s + "/window/new", {"type": "tab"})["handle"]
            wd("POST", s + "/window", {"handle": tab})
            wd("POST", s + "/url", {"url": url})  # returns at once: the pages load together
            tabs.append(tab)
        end = time.time() + 12  # a page still loading after this is photographed as it is
        waiting_for = list(tabs)
        while waiting_for and time.time() < end:
            for tab in list(waiting_for):
                try:
                    wd("POST", s + "/window", {"handle": tab})
                    if run(s, "return location.href != 'about:blank' && document.readyState != 'loading'"):
                        waiting_for.remove(tab)
                except (OSError, KeyError, ValueError):
                    pass  # in the middle of loading
            time.sleep(0.3)
        time.sleep(1.2)  # let them draw
        for i, tab in enumerate(tabs):
            try:
                wd("POST", s + "/window", {"handle": tab})
                time.sleep(0.3)
                results[i] = photograph(s)
            except SystemExit as e:
                results[i] = e
            except (OSError, KeyError, ValueError) as e:
                results[i], broken = (None, "browser failed (%s)" % e), True
            try:
                wd("DELETE", s + "/cookie")
                wd("DELETE", s + "/window")  # closes this tab
            except (OSError, KeyError, ValueError):
                broken = True
        wd("POST", s + "/window", {"handle": home})
    except (OSError, KeyError, ValueError) as e:
        say("browser: %s" % e)
        broken = True
    if broken:
        FOX.close()  # something broke: the next pages get a fresh browser
    return results


def check_first(url):
    """"" or "refused"; ends with SystemExit if there must be no picture."""
    if shows_ip(urllib.parse.unquote(url).replace("/", " ").replace("[", " ").replace("]", " ")):
        sys.exit("the address holds an IP address: no picture")
    if not public(url):
        sys.exit("not a public web address")
    if opted_out(url):
        sys.exit("the site opted out of screenshots")
    if not allowed(url):
        sys.exit("robots.txt does not allow a screenshot")
    return asked_not_to(url)


def finish(url, result, form):
    """The browser's result made into the answer, with the page's own preview picture where a wall stood."""
    if isinstance(result, SystemExit):
        raise result
    png, why = result
    if png is None:
        say(why + ": trying the page's own preview picture")
        try:
            png, why = own_picture(url), "the page's own preview picture"
        except (OSError, ValueError) as e:
            sys.exit("no picture: show the title card (%s)" % e)
        if png is None:
            sys.exit("no picture: show the title card")
    say("from: " + why)
    return shrink(png, form)


def guarded(work, *args):
    """The result of work, or its reason for failing as SystemExit: one bad page must not end the others."""
    try:
        return work(*args)
    except SystemExit as e:
        return e
    except Exception as e:
        return SystemExit(repr(e))


def take_many(urls, form):
    """For every address the picture as bytes, or SystemExit with the reason."""
    if GRADE:
        results = [guarded(grade_check, u) for u in urls]
        load = [i for i, c in enumerate(results) if c == ""]
        if load:
            for i, result in zip(load, grade_tabs([urls[i] for i in load])):
                results[i] = result
        return results
    with concurrent.futures.ThreadPoolExecutor(len(urls) or 1) as pool:
        checks = list(pool.map(lambda u: guarded(check_first, u), urls))
    results = [c if isinstance(c, SystemExit) else (None, "the site refused (403)") for c in checks]
    load = [i for i, c in enumerate(checks) if c == ""]
    if load:
        for i, result in zip(load, browser_many([urls[i] for i in load])):
            if len(load) > 1 and not isinstance(result, SystemExit) and result[1].startswith("browser failed"):
                result = browser_many([urls[i]])[0]  # once more, alone
            results[i] = result
    return [guarded(finish, u, r, form) for u, r in zip(urls, results)]


def take(url, form):
    result = take_many([url], form)[0]
    if isinstance(result, SystemExit):
        raise result
    return result


def serve():
    """Each line holds one or more addresses; each is answered in order with "OK <length>" and a PNG, or "ERR <why>"."""
    out = sys.stdout.buffer
    for line in sys.stdin:
        for result in take_many(line.split(), "png"):
            if isinstance(result, SystemExit):
                out.write(b"ERR " + " ".join(str(result).split()).encode()[:300] + b"\n")
            else:
                out.write(b"OK %d\n" % len(result) + result)
            out.flush()
    FOX.close()


def main():
    if sys.argv[1] == "--serve":
        return serve()
    try:
        sys.stdout.buffer.write(take(sys.argv[1], os.environ.get("DARKSHOT_FORMAT", "jxl")))
    finally:
        FOX.close()


def shrink(data, form):
    """At most 720 pixels wide, as JPEG XL (or PNG for the web server, which encodes it itself). Done in here, inside the cage, because the picture may come from a stranger."""
    kind = "png" if data.startswith(b"\x89PNG") else "jpeg" if data.startswith(b"\xff\xd8\xff") else "gif" if data.startswith(b"GIF8") else \
        "webp" if data[:4] == b"RIFF" and data[8:12] == b"WEBP" else None
    if kind is None:
        sys.exit("not a picture")
    small = subprocess.run(["magick", kind + ":-[0]", "-resize", "720x>", "-strip", "png:-"], input=data, capture_output=True, check=True, timeout=30).stdout
    if form == "png":
        return small
    return subprocess.run(["cjxl", "-", "-", "-d", "1.0", "--quiet"], input=small, capture_output=True, check=True, timeout=30).stdout


main()
