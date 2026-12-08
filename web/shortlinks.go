package main

// "Make better link" in the webmaster tools: flowsearch.org/<name> redirects to a longer address.
//   * only with a webmaster account (up to 50 links each), so every link has somebody behind it
//   * a name that is already a page of Flowsearch cannot be taken; words used for fake log-in pages are refused,
//     and a big brand's name may only point to that brand
//   * only public http(s) addresses; no adult sites; nothing is downloaded or copied, the visitor is just sent on
// The links are kept in shortlinks.jsonl (the last line for a name counts; an empty address means deleted).

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var shortPath = fsData + "/shortlinks.jsonl"

type shortLink struct {
	Name string `json:"n"`
	URL  string `json:"to"`
	User string `json:"u"`
}

const shortPerUser = 50

var (
	shortMu    sync.Mutex
	shortMap   map[string]shortLink
	shortName  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,29}$`)
	shortNever = []string{"login", "log-in", "signin", "sign-in", "signup", "verify", "secure", "security", "password", "passwort", "bank", "wallet", "admin", "account", "konto", "anmelden", "support", "official", "flowsearch"}
	shortBrand = []string{"google", "youtube", "apple", "icloud", "microsoft", "outlook", "amazon", "paypal", "facebook", "instagram", "whatsapp", "netflix", "steam", "roblox", "discord", "github", "tiktok", "sparkasse", "telekom"}
)

func shortLoad() { // with shortMu held
	if shortMap != nil {
		return
	}
	shortMap = map[string]shortLink{}
	f, err := os.Open(shortPath)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var l shortLink
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Name == "" {
			continue
		}
		if l.URL == "" {
			delete(shortMap, l.Name)
		} else {
			shortMap[l.Name] = l
		}
	}
}

// shortTarget: where flowsearch.org/<name> leads, or "".
func shortTarget(name string) string {
	shortMu.Lock()
	defer shortMu.Unlock()
	shortLoad()
	return shortMap[strings.ToLower(strings.TrimSuffix(name, "/"))].URL
}

// shortCheck: the cleaned address, or why the link cannot be made.
func shortCheck(name, raw string) (string, string) {
	if !shortName.MatchString(name) {
		return "", "The name needs 3 to 30 letters, digits or hyphens."
	}
	if _, pattern := http.DefaultServeMux.Handler(&http.Request{Method: "GET", URL: &url.URL{Path: "/" + name}, Host: "flowsearch.org"}); pattern != "/" {
		return "", "That name is a page of Flowsearch."
	}
	for _, w := range shortNever {
		if strings.Contains(name, w) {
			return "", "That name is not allowed."
		}
	}
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 500 || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return "", "That is not a web address."
	}
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, ".") || net.ParseIP(host) != nil || strings.HasSuffix(host, ".local") || host == "flowsearch.org" || host == "www.flowsearch.org" {
		return "", "That address cannot be used."
	}
	if adultHost(host) {
		return "", "That website cannot be linked."
	}
	for _, b := range shortBrand {
		if strings.Contains(name, b) {
			labels := strings.Split(host, ".")
			if len(labels) < 2 || labels[len(labels)-2] != b {
				return "", "A name with “" + b + "” may only lead to " + b + " itself."
			}
		}
	}
	return u.String(), ""
}

func shortPage(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if user == "" {
		wmGo(w, r, "Please log in first.")
		return
	}
	msg := r.URL.Query().Get("msg")
	if r.Method == http.MethodPost {
		back := func(m string) {
			http.Redirect(w, r, "/webmaster/link?msg="+url.QueryEscape(m), http.StatusSeeOther)
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if !csrfOK(r, user) {
			back("Please reload the page and try again.")
			return
		}
		name := strings.ToLower(strings.TrimSpace(r.PostFormValue("name")))
		del := r.PostFormValue("delete") != ""
		to, why := "", ""
		if !del {
			if to, why = shortCheck(name, r.PostFormValue("url")); why != "" {
				back(why)
				return
			}
		}
		shortMu.Lock()
		defer shortMu.Unlock()
		shortLoad()
		old, taken := shortMap[name]
		if del {
			if !taken || old.User != user {
				back("That link is not yours.")
				return
			}
			delete(shortMap, name)
		} else {
			if taken && old.User != user {
				back("That name is taken.")
				return
			}
			mine := 0
			for _, l := range shortMap {
				if l.User == user {
					mine++
				}
			}
			if !taken && mine >= shortPerUser {
				back("An account can have up to 50 links.")
				return
			}
			shortMap[name] = shortLink{name, to, user}
		}
		line, _ := json.Marshal(shortLink{name, to, user})
		appendLine(shortPath, string(line))
		if del {
			back("Deleted.")
		} else {
			back("Ready: flowsearch.org/" + name)
		}
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	csrf := csrfFor(user)
	shortMu.Lock()
	shortLoad()
	var mine []shortLink
	for _, l := range shortMap {
		if l.User == user {
			mine = append(mine, l)
		}
	}
	shortMu.Unlock()
	sort.Slice(mine, func(i, j int) bool { return mine[i].Name < mine[j].Name })
	var b strings.Builder
	b.WriteString(`<div style="max-width:720px;margin:0 auto;padding:24px 16px 60px"><p><a href="/webmaster">← Webmaster tools</a></p><h1>Make better link</h1><p class=lead>A short address on flowsearch.org that sends visitors on to your page. Nothing is copied.</p>`)
	if msg != "" {
		b.WriteString(`<div class=msg>` + html.EscapeString(msg) + `</div>`)
	}
	fmt.Fprintf(&b, `<div class=panel><form method=post action=/webmaster/link style="display:flex;flex-direction:column;gap:10px"><input type=hidden name=csrf value="%s"><label>Long address<input type=text name=url required maxlength=500 placeholder="https://example.com/a/very/long/page" style="width:100%%"></label><label>flowsearch.org/<input type=text name=name required maxlength=30 pattern="[a-z0-9][a-z0-9-]{2,29}" placeholder="myname"></label><button>Make link</button></form></div>`, csrf)
	if len(mine) > 0 {
		b.WriteString(`<div class=panel><h2>Your links</h2>`)
		for _, l := range mine {
			fmt.Fprintf(&b, `<form method=post action=/webmaster/link style="display:flex;gap:10px;align-items:center;margin:8px 0"><input type=hidden name=csrf value="%s"><input type=hidden name=name value="%s"><span style="flex:1;word-break:break-all"><a href="/%s">flowsearch.org/%s</a> → %s</span><button name=delete value=1>Delete</button></form>`,
				csrf, html.EscapeString(l.Name), html.EscapeString(l.Name), html.EscapeString(l.Name), html.EscapeString(l.URL))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	fmt.Fprint(w, wmPageHTML("Make better link", b.String()))
}

func init() { http.HandleFunc("/webmaster/link", shortPage) }
