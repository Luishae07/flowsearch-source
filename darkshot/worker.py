"""Takes the screenshots the web server asks for: each <job>.url in the queue gets a <job>.png or a <job>.err.
Never two pages of one website side by side. One caged browser (darkshot.sh --serve) stays running."""
import contextlib
import fcntl
import json
import os
import select
import subprocess
import sys
import time
import urllib.parse

HERE = os.path.dirname(os.path.realpath(__file__))
PLACE = sys.argv[1] if sys.argv[1:] in (["de"], ["grade"], ["grade-eu"]) else ""  # "worker.py de" / "grade": their own queue and browser
QUEUE = "/media/data/mysearch/darkshots/queue" + ("-" + PLACE if PLACE else "")
BROWSER = "darkshot-browser" + ("-" + PLACE if PLACE else "") + ".service"
LAST = "/media/data/mysearch/darkshots/last" + ("-eu" if PLACE == "grade-eu" else "")  # US and EU look at a site together
PATIENCE = 240  # seconds the web server waits for a picture
TABS = 5  # pages loaded side by side in the one browser window, each of another website
cage = None


def host_of(url):
    host = (urllib.parse.urlsplit(url).hostname or "").removeprefix("www.")
    return "".join(c for c in host if c.isalnum() or c in ".-").strip(".")


def too_soon(url):
    return False  # no waiting between visits of one website (never two at once though: one of each in a batch)


def waiting():
    jobs = []
    for name in os.listdir(QUEUE):
        path = os.path.join(QUEUE, name)
        try:
            age = time.time() - os.path.getmtime(path)
            if age > PATIENCE:
                os.remove(path)  # nobody waits for it any more
            elif name.endswith(".url") and not any(os.path.exists(path[:-4] + e) for e in (".png", ".err")):
                jobs.append((age, path))
        except OSError:
            pass
    # a person is waiting for the ones named "0-…" (the "Sniff again" button): they go first, then the oldest
    return [path for _, path in sorted(jobs, key=lambda j: (os.path.basename(j[1]).startswith("0-"), j[0]), reverse=True)]


def stop():
    global cage
    subprocess.run(["systemctl", "stop", BROWSER], capture_output=True)
    if cage:
        cage.kill()
        cage.wait()
    cage = None


@contextlib.contextmanager
def my_turn():
    """Only one country's tunnel is up at a time: wait for the turn, switch to this worker's country, work."""
    with open("/run/flowsearch-vpn.lock", "w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        subprocess.run([os.path.join(HERE, "vpn.sh")] + ([PLACE] if PLACE else []), capture_output=True, timeout=40)
        yield


def note_exit():
    """Writes down the address the browser comes out with (the VPN's), for flowsearch.org/bots."""
    ns = {"de": "darkshot_ch", "grade-eu": "darkshot_eu"}.get(PLACE, "darkshot")
    name = {"de": "ch", "grade-eu": "eu"}.get(PLACE, "us")
    try:
        subprocess.run([os.path.join(HERE, "vpn.sh")] + ([PLACE] if name != "us" else []), check=True, capture_output=True, timeout=30)
        trace = subprocess.run(["ip", "netns", "exec", ns, "curl", "-4", "-s", "-m", "15", "--resolve", "www.cloudflare.com:443:104.16.123.96",
                                "https://www.cloudflare.com/cdn-cgi/trace"], capture_output=True, text=True, timeout=25).stdout
        found = dict(line.split("=", 1) for line in trace.split() if "=" in line)
        if found.get("ip"):
            with open("/media/data/mysearch/darkshots/exit-" + name + ".txt", "w") as f:
                f.write(found["ip"] + " " + found.get("loc", ""))
            # and the history, for the "was it us?" box: every address with the first and last time it was ours
            path, now = "/media/data/mysearch/darkshots/exits.json", int(time.time())
            try:
                with open(path) as f:
                    past = json.load(f)
            except (OSError, ValueError):
                past = {}
            past.setdefault(found["ip"], {"first": now})["last"] = now
            with open(path + "." + (PLACE or "us"), "w") as f:
                json.dump(past, f)
            os.replace(path + "." + (PLACE or "us"), path)
    except (OSError, subprocess.SubprocessError, ValueError) as e:
        print("could not look up the VPN address:", e, flush=True)


def ask(urls):
    """The pages from the lasting browser, side by side: for each its PNG as bytes, or the reason as a string."""
    global cage
    if cage is None or cage.poll() is not None:
        note_exit()
        cage =subprocess.Popen([os.path.join(HERE, "darkshot.sh"), "--serve"] + ([PLACE] if PLACE else []), stdin=subprocess.PIPE, stdout=subprocess.PIPE, bufsize=0)
    end, got, results = time.time() + 150, bytearray(), []

    def more():
        left = end - time.time()
        if left <= 0 or not select.select([cage.stdout], [], [], left)[0]:
            raise OSError("took too long")
        part = os.read(cage.stdout.fileno(), 1 << 16)
        if not part:
            raise OSError("the browser cage ended")
        got.extend(part)

    try:
        cage.stdin.write(" ".join(urls).encode() + b"\n")
        for _ in urls:
            while b"\n" not in got:
                more()
            head = bytes(got[:got.index(b"\n")])
            del got[:len(head) + 1]
            if head.startswith(b"ERR "):
                results.append(head[4:].decode("utf-8", "replace"))
                continue
            size = int(head.removeprefix(b"OK "))
            while len(got) < size:
                more()
            results.append(bytes(got[:size]))
            del got[:size]
    except (OSError, ValueError) as e:
        stop()
        results += [str(e)] * (len(urls) - len(results))
    return results


os.makedirs(QUEUE, exist_ok=True)
os.makedirs(LAST, exist_ok=True)
with my_turn():
    note_exit()
used = time.time()
while True:
    if PLACE and cage and time.time() - used > (600 if PLACE.startswith("grade") else 120):
        stop()  # an idle browser gives its memory back (the graders' ones stay 10 minutes)
    if waiting():
        used = time.time()
        time.sleep(0.7)  # a moment, so that pages asked for together go together
    batch, hosts = [], set()
    for job in waiting():
        try:
            url = open(job).read().strip()
        except OSError:
            continue
        if not url.startswith(("https://", "http://")) or any(c.isspace() for c in url) or not host_of(url) or host_of(url) in hosts or too_soon(url):
            continue
        hosts.add(host_of(url))
        with open(os.path.join(LAST, host_of(url)), "w"):
            pass
        batch.append((job, url))
        if len(batch) == (10 if PLACE.startswith("grade") else TABS):
            break
    # somebody is waiting for a "0-…" one: those alone, so that the batch is as quick as its slowest page (not the bulk ones' pages)
    if any(os.path.basename(job).startswith("0-") for job, _ in batch):
        batch = [(job, url) for job, url in batch if os.path.basename(job).startswith("0-")]
    if batch:
        started = time.time()
        with my_turn():
            results = ask([url for _, url in batch])
        for (job, url), result in zip(batch, results):
            try:
                if isinstance(result, bytes):
                    with open(job[:-4] + ".png.new", "wb") as f:
                        f.write(result)
                    os.rename(job[:-4] + ".png.new", job[:-4] + ".png")
                    print("picture of %s in %.1f s (%d tabs)" % (host_of(url), time.time() - started, len(batch)), flush=True)
                else:
                    with open(job[:-4] + ".err", "w") as f:
                        f.write(result[:300])
                    print("none of %s: %s" % (host_of(url), result[:200]), flush=True)
            except OSError as e:
                print("could not store %s: %s" % (host_of(url), e), flush=True)
    time.sleep(0.3)
