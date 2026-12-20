// Who may be photographed: public addresses only, robots.txt, opt-outs, the page's own wishes, and no IP addresses in a picture.
package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// no is a final "no picture" with its reason (any other error is a failure of the browser).
type no struct{ why string }

func (e no) Error() string { return e.why }

func refuse(format string, a ...any) error { return no{fmt.Sprintf(format, a...)} }

var (
	agent     = "Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0 FlowsearchShot/1.0 (+https://flowsearch.org/bots)"
	languages = "en-US, en"
	place     = os.Getenv("DARKSHOT_PLACE")
	grade     = strings.HasPrefix(place, "grade") // privacy grades: no picture, only what uBlock blocks
)

func init() {
	// the screenshots for the German pages: Swiss exit, German language, and a name of their own (still "FlowsearchShot")
	if place == "de" {
		agent = strings.Replace(agent, "FlowsearchShot/1.0", "FlowsearchShot-CH/1.0", 1)
		languages = "de-DE, de, en"
	}
	if grade { // the privacy grades have their own name (both exits)
		agent = strings.Replace(agent, "FlowsearchShot/1.0", "FlowsearchTrackerSniffer/1.0", 1)
		if place == "grade-eu" { // the Dutch one: "Snuffelaar" is Dutch for sniffer
			agent = strings.Replace(agent, "FlowsearchTrackerSniffer/1.0 (+", "FlowsearchTrackerSniffer-NL/1.0 (Snuffelaar; Aangedreven door koekjes; +", 1)
		}
		if place == "grade-jp" { // the Japanese one: "kunkun" is the sound of sniffing
			agent = strings.Replace(agent, "FlowsearchTrackerSniffer/1.0 (+", "FlowsearchTrackerSniffer-JP/1.0 (Kunkun; Onigiri-powered; +", 1)
		}
	}
}

var (
	ipv4 = regexp.MustCompile(`(?:\d{1,3}\.){3}\d{1,3}`)
	ipv6 = regexp.MustCompile(`[0-9a-fA-F]{0,4}(?::[0-9a-fA-F]{0,4}){2,7}`)
)

func wordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// addresses finds the IP addresses in a text that do not stick to something else (a version number, a longer word).
// (loose: only digits and dots count as sticking to an IPv4 address, so that fewer of our own slip through)
func addresses(text string, loose bool) []netip.Addr {
	var found []netip.Addr
	for i, re := range []*regexp.Regexp{ipv4, ipv6} {
		for _, at := range re.FindAllStringIndex(text, -1) {
			before, _ := utf8.DecodeLastRuneInString(text[:at[0]])
			after, size := utf8.DecodeRuneInString(text[at[1]:])
			sticks := wordRune
			if loose && i == 0 {
				sticks = unicode.IsDigit
			}
			if at[0] > 0 && (sticks(before) || before == []rune{'.', ':'}[i]) {
				continue
			}
			if at[1] < len(text) {
				if sticks(after) || i == 1 && after == ':' {
					continue
				}
				if next, _ := utf8.DecodeRuneInString(text[at[1]+size:]); i == 0 && after == '.' && unicode.IsDigit(next) {
					continue
				}
			}
			if a, err := netip.ParseAddr(text[at[0]:at[1]]); err == nil {
				found = append(found, a)
			}
		}
	}
	return found
}

// showsIP: the text holds an IP address (a page like that could even show the address of this server).
func showsIP(text string) bool {
	for _, a := range addresses(text, false) {
		if a.Is4() || len(a.String()) >= 10 {
			return true
		}
	}
	return false
}

// showsMine: the text shows this home connection's address. If it could not be looked up, any address counts.
func showsMine(text string) bool {
	var nets []netip.Prefix
	v4 := false
	for _, word := range strings.Fields(os.Getenv("DARKSHOT_MINE")) {
		a, err := netip.ParseAddr(word)
		if err != nil {
			continue
		}
		bits := 64 // IPv6: the whole home network (the first half of the address) is ours
		if a.Is4() {
			bits, v4 = 32, true
		}
		p, err := a.Prefix(bits)
		if err == nil {
			nets = append(nets, p)
		}
	}
	if !v4 {
		return showsIP(text)
	}
	for _, a := range addresses(text, true) {
		for _, n := range nets {
			if n.Contains(a) {
				return true
			}
		}
	}
	return false
}

var notGlobal = func() (list []netip.Prefix) {
	for _, s := range []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24",
		"192.0.2.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4",
		"::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20", "fc00::/7", "fe80::/10", "ff00::/8"} {
		list = append(list, netip.MustParsePrefix(s))
	}
	return
}()

// public: an http(s) address whose name leads only to public machines.
func public(address string) bool {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	found, err := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname())
	if err != nil || len(found) == 0 {
		return false
	}
	for _, a := range found {
		a = a.Unmap().WithZone("")
		for _, n := range notGlobal {
			if n.Contains(a) {
				return false
			}
		}
	}
	return true
}

var web = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("too many redirects")
	}
	if !public(r.URL.String()) { // a redirect must not lead to this machine or the home network
		return errors.New("redirect to an address that is not public")
	}
	return nil
}}

func ask(address string) (*http.Response, error) {
	r, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", agent)
	r.Header.Set("Accept-Language", strings.ReplaceAll(languages, " ", ""))
	return web.Do(r)
}

type status int

func (s status) Error() string { return fmt.Sprintf("HTTP error %d", int(s)) }

func get(address string, limit int64) ([]byte, error) {
	answer, err := ask(address)
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()
	if answer.StatusCode >= 300 {
		return nil, status(answer.StatusCode)
	}
	return io.ReadAll(io.LimitReader(answer.Body, limit))
}

var (
	hidden    = regexp.MustCompile(`(?is)<!--.*?-->|<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>`)
	metaTag   = regexp.MustCompile(`(?is)<meta\b(?:[^>"']|"[^"]*"|'[^']*')*>`)
	attribute = regexp.MustCompile(`([^\s=/>"']+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?`)
)

// metas: the attributes of every <meta> tag of a page.
func metas(page []byte) (all []map[string]string) {
	for _, tag := range metaTag.FindAllString(hidden.ReplaceAllString(string(page), " "), -1) {
		a := map[string]string{}
		for _, m := range attribute.FindAllStringSubmatch(tag[len("<meta"):len(tag)-1], -1) {
			a[strings.ToLower(m[1])] = html.UnescapeString(m[2] + m[3] + m[4])
		}
		all = append(all, a)
	}
	return
}

func isPicture(data []byte) string {
	s := string(data[:min(len(data), 12)])
	switch {
	case strings.HasPrefix(s, "\x89PNG"):
		return "png"
	case strings.HasPrefix(s, "\xff\xd8\xff"):
		return "jpeg"
	case strings.HasPrefix(s, "GIF8"):
		return "gif"
	case len(s) == 12 && s[:4] == "RIFF" && s[8:] == "WEBP":
		return "webp"
	}
	return ""
}

// ownPicture: the picture the page itself offers for previews (og:image), or nil. A page that refuses us gives none.
func ownPicture(address string) ([]byte, error) {
	page, err := get(address, 1<<20)
	if err != nil {
		return nil, err
	}
	image := ""
	for _, a := range metas(page) {
		name := a["property"]
		if name == "" {
			name = a["name"]
		}
		if n := strings.ToLower(name); image == "" && (n == "og:image" || n == "twitter:image") {
			image = a["content"]
		}
	}
	if image == "" {
		return nil, nil
	}
	base, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	where, err := base.Parse(image)
	if err != nil || !public(where.String()) || !allowed(where.String()) {
		return nil, err
	}
	data, err := get(where.String(), 8<<20)
	if err != nil || isPicture(data) == "" {
		return nil, err
	}
	return data, nil
}

// robotsAllows follows RFC 9309: the group with our name, else the "*" group; the longest matching rule decides, "allow" wins a tie.
func robotsAllows(text, name, target string) bool {
	type rule struct {
		allow bool
		path  string
	}
	groups := map[string][]rule{}
	var agents []string
	fresh := true
	for _, line := range strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' }) {
		line, _, _ = strings.Cut(line, "#")
		key, value, colon := strings.Cut(line, ":")
		if !colon {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		switch key {
		case "user-agent":
			if !fresh {
				agents = nil
			}
			a := strings.ToLower(value)
			agents = append(agents, a)
			if _, ok := groups[a]; !ok {
				groups[a] = []rule{}
			}
			fresh = true
		case "allow", "disallow":
			fresh = false
			if value != "" {
				for _, a := range agents {
					groups[a] = append(groups[a], rule{key == "allow", value})
				}
			}
		}
	}
	rules, ok := groups[strings.ToLower(name)]
	if !ok {
		rules = groups["*"]
	}
	longest, allow := 0, true
	for _, r := range rules {
		pattern := strings.ReplaceAll(regexp.QuoteMeta(r.path), `\*`, ".*")
		if strings.HasSuffix(pattern, `\$`) {
			pattern = strings.TrimSuffix(pattern, `\$`) + "$"
		}
		re, err := regexp.Compile("^" + pattern)
		if err != nil || !re.MatchString(target) {
			continue
		}
		if n := utf8.RuneCountInString(r.path); n > longest || n == longest && r.allow {
			longest, allow = n, r.allow
		}
	}
	return allow
}

func allowed(address string) bool {
	u, err := url.Parse(address)
	if err != nil {
		return false
	}
	text, err := get(u.Scheme+"://"+u.Host+"/robots.txt", 512<<10)
	if code := status(0); errors.As(err, &code) {
		return code == 404 || code == 410
	}
	if err != nil {
		return false
	}
	target := u.EscapedPath()
	if target == "" {
		target = "/"
	}
	if u.RawQuery != "" {
		target += "?" + u.RawQuery
	}
	names := []string{"FlowsearchShot"}
	if strings.Contains(agent, "TrackerSniffer") {
		names = append(names, "FlowsearchTrackerSniffer") // a "no" to either name counts
	}
	for _, n := range names {
		if !robotsAllows(string(text), n, target) {
			return false
		}
	}
	return true
}

const optOutFile = "/media/data/mysearch/shot-optout-hosts.txt" // the same list the web server keeps (shotoptout.go)

func bare(host string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(host)), "www.")
}

func optedOut(address string) (bool, error) {
	data, err := os.ReadFile(optOutFile) // no list, no screenshot
	if err != nil {
		return true, err
	}
	listed := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if h := bare(line); h != "" {
			listed[h] = true
		}
	}
	u, err := url.Parse(address)
	if err != nil {
		return true, err
	}
	labels := strings.Split(bare(u.Hostname()), ".")
	for i := range labels {
		if listed[strings.Join(labels[i:], ".")] {
			return true, nil
		}
	}
	return false, nil
}

// noWord: the first word in a robots header or meta tag that forbids a picture, or "".
func noWord(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return r == ',' || r == ';' || r == ':' || unicode.IsSpace(r) })
	for i := 0; i < len(words); i++ {
		switch words[i] {
		case "max-image-preview": // its value "none" forbids a preview, any other value forbids nothing
			if i+1 < len(words) && words[i+1] == "none" {
				return "max-image-preview:none"
			}
			i++
		case "noimageindex", "nosnippet", "none":
			return words[i]
		}
	}
	return ""
}

// askedNotTo looks at the page's own answer before any browser opens it: walled means it answered 403.
func askedNotTo(address string) (walled bool, err error) {
	answer, err := ask(address)
	if err != nil {
		return false, refuse("could not connect: %v", err)
	}
	defer answer.Body.Close()
	if answer.StatusCode == 403 {
		return true, nil
	}
	if answer.StatusCode >= 300 {
		return false, refuse("the site answered %d: no picture", answer.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(answer.Body, 256<<10))
	if err != nil {
		return false, refuse("could not read the page: %v", err)
	}
	if final := answer.Request.URL.String(); final != address {
		out, err := optedOut(final)
		if err != nil {
			return false, refuse("%v", err)
		}
		if out || !allowed(final) {
			return false, refuse("the page leads to one that must not be photographed")
		}
	}
	said := ""
	for _, a := range metas(body) {
		switch strings.ToLower(a["name"]) {
		case "robots", "googlebot", "googlebot-image", "bingbot", "flowsearchshot":
			said += "," + a["content"]
		}
	}
	word := noWord(strings.Join(answer.Header.Values("X-Robots-Tag"), ","))
	if word == "" {
		word = noWord(said)
	}
	if word != "" {
		return false, refuse("the site says %s: no picture", word)
	}
	return false, nil
}

func checkFirst(address string) (walled bool, err error) {
	plain, e := url.PathUnescape(address)
	if e != nil {
		plain = address
	}
	if showsIP(strings.NewReplacer("/", " ", "[", " ", "]", " ").Replace(plain)) {
		return false, refuse("the address holds an IP address: no picture")
	}
	if !public(address) {
		return false, refuse("not a public web address")
	}
	out, err := optedOut(address)
	if err != nil {
		return false, refuse("%v", err)
	}
	if out {
		return false, refuse("the site opted out of screenshots")
	}
	if !allowed(address) {
		return false, refuse("robots.txt does not allow a screenshot")
	}
	return askedNotTo(address)
}
