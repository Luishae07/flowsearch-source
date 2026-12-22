package main

// Robots.txt cards (/robots). The websites in search results have their robots.txt read in the background and kept, one file a site,
// and each gets a card: which bots are shut out, and the file itself. Nothing about the visitor or the search goes with it, and there is
// deliberately no list of the newest cards, which would show what was just searched for. A visit to a card never fetches anything.

import (
	"context"
	"encoding/json"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var robotCardBots = []string{"Googlebot", "Bingbot", "GPTBot", "ClaudeBot", "Google-Extended", "CCBot", "PerplexityBot", "Bytespider", "Applebot-Extended"}

type robotCard struct {
	Host string `json:"host"`
	At   int64  `json:"at"`
	Code int    `json:"code"` // the status the site answered with, 0 if it did not answer
	Body string `json:"body,omitempty"`
}

var (
	robotCardDir   = fsData + "/robots"
	robotCardQueue = make(chan string, 500)
	robotCardMu    sync.Mutex
	robotCardBusy  = map[string]bool{}
	robotCardIndex = map[string][]string{} // host -> the bots it shuts out, for the table on /robots
)

func robotCardHost(h string) string {
	h = strings.TrimPrefix(strings.ToLower(h), "www.")
	if len(h) > 200 || !strings.Contains(h, ".") || strings.HasPrefix(h, ".") || strings.Contains(h, "..") || net.ParseIP(h) != nil {
		return ""
	}
	for _, c := range h {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			return ""
		}
	}
	return h
}

func robotCardFile(host string) string { return robotCardDir + "/" + host + ".json" }

// queueRobotCard asks for the card of a site; it never waits. A card is made again after a week at the earliest.
func queueRobotCard(host string) {
	if host = robotCardHost(host); host == "" {
		return
	}
	if st, err := os.Stat(robotCardFile(host)); err == nil && time.Since(st.ModTime()) < 7*24*time.Hour {
		return
	}
	robotCardMu.Lock()
	defer robotCardMu.Unlock()
	if robotCardBusy[host] {
		return
	}
	select {
	case robotCardQueue <- host:
		robotCardBusy[host] = true
	default: // too much waiting: the next search asks again
	}
}

func hasRobotCard(host string) bool {
	host = robotCardHost(host)
	robotCardMu.Lock()
	defer robotCardMu.Unlock()
	_, ok := robotCardIndex[host]
	return ok
}

func fetchRobotCard(host string) robotCard {
	card := robotCard{Host: host, At: time.Now().Unix()}
	// through the VPN, like the webmaster tools' scan (sitemapscan.go): the website never sees the address of this server
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	code, body := scanFetch(ctx, "https://"+host+"/robots.txt", "&card=1")
	card.Code = code
	if code == 200 {
		text := strings.ToValidUTF8(clip(body, 500<<10), "")
		if strings.HasPrefix(strings.TrimSpace(text), "<") { // a web page answered where the file should be
			card.Code = 404
		} else {
			card.Body = text
		}
	}
	return card
}

// robotBanned says whether the file forbids this bot the front page: its own group if it has one, else the group for everyone.
func robotBanned(body, bot string) bool {
	var own, star []robotRule
	var agents []string
	named, lastWasAgent := false, false
	bot = strings.ToLower(bot)
	for _, line := range strings.Split(body, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if !lastWasAgent {
				agents = nil
			}
			agents = append(agents, strings.ToLower(v))
			named = named || strings.ToLower(v) == bot
			lastWasAgent = true
		case "allow", "disallow":
			lastWasAgent = false
			if v == "" || strings.Count(v, "*") > 5 {
				continue
			}
			for _, a := range agents {
				if a == bot {
					own = append(own, robotRule{k == "allow", v})
				} else if a == "*" {
					star = append(star, robotRule{k == "allow", v})
				}
			}
		default:
			lastWasAgent = false
		}
	}
	if named {
		return !robotsAllows(own, "/")
	}
	return !robotsAllows(star, "/")
}

func robotBannedList(body string) []string {
	out := []string{}
	for _, bot := range robotCardBots {
		if robotBanned(body, bot) {
			out = append(out, bot)
		}
	}
	return out
}

func robotCardWorker() {
	for host := range robotCardQueue {
		card := fetchRobotCard(host)
		b, err := json.Marshal(card)
		// no answer may just mean the VPN was not ready: nothing is saved, a later search asks again
		if err == nil && card.Code != 0 && os.WriteFile(robotCardFile(host)+".new", b, 0o644) == nil && os.Rename(robotCardFile(host)+".new", robotCardFile(host)) == nil {
			banned := robotBannedList(card.Body)
			robotCardMu.Lock()
			robotCardIndex[host] = banned
			robotCardMu.Unlock()
		}
		robotCardMu.Lock()
		delete(robotCardBusy, host)
		robotCardMu.Unlock()
	}
}

func readRobotCard(host string) (robotCard, bool) {
	var c robotCard
	if host == "" {
		return c, false
	}
	b, err := os.ReadFile(robotCardFile(host))
	return c, err == nil && json.Unmarshal(b, &c) == nil
}

func robotCardsLoad() {
	entries, _ := os.ReadDir(robotCardDir)
	for _, e := range entries {
		if host, ok := strings.CutSuffix(e.Name(), ".json"); ok {
			if c, ok := readRobotCard(host); ok {
				banned := robotBannedList(c.Body)
				robotCardMu.Lock()
				robotCardIndex[host] = banned
				robotCardMu.Unlock()
			}
		}
	}
}

const robotCardCSS = `<style>.rc-badge{display:inline-block;padding:4px 12px;border-radius:999px;margin:0 6px 6px 0;border:1px solid var(--acc);font-size:14px}.rc-no{border-color:#e5484d;color:#e5484d}.rc-file{white-space:pre-wrap;overflow-wrap:anywhere;font:13px/1.5 monospace;max-height:520px;overflow:auto}.rc-form{display:flex;gap:8px;margin:0 0 16px}.rc-form input{flex:1;min-width:0}</style>`

const robotCardForm = `<form class=rc-form action=/robots method=get><input type=text name=site placeholder="example.com" aria-label="Website"><button class=btn>Show its card</button></form>`

func robotCardsPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if s := strings.TrimSpace(r.URL.Query().Get("site")); s != "" {
		if u, err := url.Parse(s); err == nil && u.Host != "" {
			s = u.Hostname()
		}
		if h := robotCardHost(strings.TrimSuffix(s, "/")); h != "" {
			http.Redirect(w, r, "/robots/"+h, http.StatusFound)
			return
		}
	}
	host := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/robots"), "/")
	if host == "" {
		robotCardsFront(w)
		return
	}
	c, ok := readRobotCard(robotCardHost(host))
	var b strings.Builder
	b.WriteString(robotCardCSS + `<main class="wrap" style="max-width:780px"><p><a class="btn ghost" href=/robots>&larr; All about the cards</a></p>`)
	if !ok {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotFound)
		b.WriteString(pageHead("No card yet", "A card is made when a website shows up in search results.") + robotCardForm + `</main>`)
		w.Write([]byte(page("No card yet - Flowsearch", "", b.String())))
		return
	}
	banned := robotBannedList(c.Body)
	kind := "🟢 Open"
	if c.Body != "" && robotBanned(c.Body, "somebot") {
		kind = "🏰 Fortress"
	} else if len(banned) > 0 {
		kind = "🟡 Picky"
	}
	if c.Code == 0 {
		kind = "❔ Did not answer"
	}
	b.WriteString(pageHead(html.EscapeString(c.Host), kind+" · read "+time.Unix(c.At, 0).UTC().Format("2 January 2006")))
	b.WriteString(`<section class=gc><h2>Bots</h2>`)
	if c.Body == "" {
		b.WriteString(`<p>No robots.txt could be read (status ` + strconv.Itoa(c.Code) + `).</p>`)
	} else {
		for _, bot := range robotCardBots {
			if robotBanned(c.Body, bot) {
				b.WriteString(`<span class="rc-badge rc-no">🚫 ` + bot + `</span>`)
			} else {
				b.WriteString(`<span class=rc-badge>✓ ` + bot + `</span>`)
			}
		}
		b.WriteString(`<p><small>🚫 means the file forbids this bot the front page. Other paths may have rules of their own.</small></p>`)
	}
	b.WriteString(`</section>`)
	if c.Body != "" {
		shown := c.Body
		if len(shown) > 20000 {
			shown = strings.ToValidUTF8(shown[:20000], "") + "\n…"
		}
		b.WriteString(`<section class=gc><h2>The file</h2><p><small>From <a href="https://` + c.Host + `/robots.txt" rel="noopener noreferrer nofollow">` + c.Host + `/robots.txt</a>, written by that website.</small></p><div class=rc-file>` + html.EscapeString(shown) + `</div></section>`)
	}
	b.WriteString(`</main>`)
	w.Write([]byte(page("robots.txt of "+c.Host+" - Flowsearch", "", b.String())))
}

func robotCardsFront(w http.ResponseWriter) {
	robotCardMu.Lock()
	total := len(robotCardIndex)
	count := map[string]int{}
	for _, banned := range robotCardIndex {
		for _, bot := range banned {
			count[bot]++
		}
	}
	robotCardMu.Unlock()
	bots := append([]string{}, robotCardBots...)
	sort.SliceStable(bots, func(i, j int) bool { return count[bots[i]] > count[bots[j]] })
	var b strings.Builder
	b.WriteString(robotCardCSS + `<main class="wrap" style="max-width:780px">` + pageHead("Robots.txt cards", strconv.Itoa(total)+" websites so far. A card is made when a website shows up in search results.") + robotCardForm + `<section class=gc><h2>Most banned bots</h2>`)
	for _, bot := range bots {
		b.WriteString(`<p><b>` + bot + `</b>: shut out by ` + strconv.Itoa(count[bot]) + `</p>`)
	}
	b.WriteString(`</section></main>`)
	w.Write([]byte(page("Robots.txt cards - Flowsearch", "", b.String())))
}

func init() {
	os.MkdirAll(robotCardDir, 0o755)
	go robotCardsLoad()
	for i := 0; i < 2; i++ { // two at a time: the VPN is shared with the screenshots and grades
		go robotCardWorker()
	}
	// /internal/robot-prefetch takes a list of hosts, one a line, from this machine only, and makes their cards in turn
	http.HandleFunc("/internal/robot-prefetch", func(w http.ResponseWriter, r *http.Request) {
		if !internalLocal(w, r) {
			return
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		hosts := strings.Fields(string(b))
		go func() {
			for _, h := range hosts {
				for queueRobotCard(h); len(robotCardQueue) > cap(robotCardQueue)/2; {
					time.Sleep(time.Second) // leave room for the sites that searches ask for
				}
			}
		}()
		io.WriteString(w, strconv.Itoa(len(hosts))+" sites taken\n")
	})
	http.HandleFunc("/robots", robotCardsPage)
	http.HandleFunc("/robots/", robotCardsPage)
}
