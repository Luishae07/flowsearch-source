package main

// Removing personal information, without proving ownership of a site.
//   * Pages that are called Impressum, Imprint or Legal notice (by their address or their title) are never shown: they exist to publish a name, an address
//     and a phone number, so they are hidden from the results, the API, the MCP server, the sitemap-like lists, the daily dump and the screenshots.
//   * Anybody can ask for ONE page that shows personal data to be removed at /webmaster/remove, with no account and no verification. To keep that from being
//     used against other people's pages, the page is fetched live and must really show personal data (at least two of: an email address, a phone number, a
//     street address with postcode, the words of a legal notice / privacy page / contact page). A page that is gone (404, 410, no such host, seen twice) is removed too.
//     Anything else needs the owner to verify the site in the webmaster tools.
//   * the removed addresses are in removed-pages.txt (one address a line); results are hidden at once (the index itself is append-only, so the entry is a filter).

import (
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var removedPagesFile = fsData + "/removed-pages.txt"

var (
	rpMu   sync.Mutex
	rpSet  = map[string]bool{}
	rpMod  time.Time
	rpAt   time.Time
	// in an address: "impressum" anywhere (/impressum, /kontaktimpressum, impressum.html), or imprint / legal notice as a whole path part
	legalU = regexp.MustCompile(`impressum|(^|[/._-])(imprint|legal[-_ ]?notice|anbieterkennzeichnung)([/._-]|$)`)
	// in a title: cut at | - – — : • · / & + , and look at every part
	titleSplit = regexp.MustCompile(`[|\-–—:•·/&+,]`)
	legalWord  = regexp.MustCompile(`(^|[^a-zäöüß])(impressum|imprint|legal notice|anbieterkennzeichnung)([^a-zäöüß]|$)`)
)

// pageKey: the address without fragment and trailing slash, with a lower-case host: the form in which removed pages are kept and compared.
func pageKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	p := strings.TrimRight(u.EscapedPath(), "/")
	k := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") + p
	if u.RawQuery != "" {
		k += "?" + u.RawQuery
	}
	return k
}

func legalNoticePage(raw, title string) bool {
	if u, err := url.Parse(raw); err == nil && legalU.MatchString(strings.ToLower(u.Path)) {
		return true
	}
	// a title is a legal notice when one of its parts is the word itself, with at most 3 words around it ("Impressum", "Kontakt / Impressum", "Impressum und
	// Datenschutz"), so that an article ABOUT the Impressum ("How to write an Impressum for your blog") is not hidden
	for _, part := range titleSplit.Split(strings.ToLower(strings.TrimSpace(title)), -1) {
		part = strings.TrimSpace(part)
		if legalWord.MatchString(part) && len(strings.Fields(part)) <= 4 {
			return true
		}
	}
	return false
}

// isPageRemoved: this page is not to be shown (an Impressum page, or one that was removed on request).
func isPageRemoved(raw, title string) bool {
	if legalNoticePage(raw, title) {
		return true
	}
	rpMu.Lock()
	defer rpMu.Unlock()
	if time.Since(rpAt) > 10*time.Second {
		rpAt = time.Now()
		if st, err := os.Stat(removedPagesFile); err == nil && !st.ModTime().Equal(rpMod) {
			if b, err := os.ReadFile(removedPagesFile); err == nil {
				m := map[string]bool{}
				for _, l := range strings.Split(string(b), "\n") {
					if l = strings.TrimSpace(l); l != "" {
						m[l] = true
					}
				}
				rpSet, rpMod = m, st.ModTime()
			}
		}
	}
	return rpSet[pageKey(raw)]
}

func removePage(raw string) {
	rpMu.Lock()
	rpSet[pageKey(raw)] = true
	f, err := os.OpenFile(removedPagesFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		f.WriteString(pageKey(raw) + "\n")
		f.Close()
		rpAt = time.Time{}
	}
	rpMu.Unlock()
	shotDeleteKey(pageShotKey(raw)) // its screenshot goes too
}

var (
	piiEmail   = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	piiPhone   = regexp.MustCompile(`(\+|00|\b0)\d[\d ()./\-]{7,}\d`)
	piiAddress = regexp.MustCompile(`\b\d{5}\s+[A-ZÄÖÜ][a-zäöüß]+|[A-ZÄÖÜ][a-zäöüß]+(straße|str\.|weg|platz|allee|gasse|ring|damm)\s+\d+|\b\d+\s+[A-Z][a-z]+ (street|road|avenue|lane|drive)\b`)
	piiLegal   = regexp.MustCompile(`(?i)impressum|angaben gemäß|verantwortlich (für|i\.s\.d)|datenschutzerklärung|privacy policy|legal notice|contact (us|details)|kontakt`)
	tagRe      = regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]+>`)
)

// piiSignals: how many kinds of personal data a page shows.
func piiSignals(text string) (n int, found []string) {
	if piiEmail.MatchString(text) {
		n++
		found = append(found, "an email address")
	}
	for _, m := range piiPhone.FindAllString(text, 20) {
		d := 0
		for _, c := range m {
			if c >= '0' && c <= '9' {
				d++
			}
		}
		if d >= 9 {
			n++
			found = append(found, "a phone number")
			break
		}
	}
	if piiAddress.MatchString(text) {
		n++
		found = append(found, "a street address")
	}
	if piiLegal.MatchString(text) {
		n++
		found = append(found, "the words of a legal or contact page")
	}
	return
}

const removeCSS = `<style>.rm{max-width:720px;margin:0 auto}.rm form{display:flex;flex-direction:column;gap:12px;margin:14px 0}.rm input[type=text]{width:100%;box-sizing:border-box}.rm .msg{padding:14px 18px;border-radius:12px;margin:0 0 16px;border:1px solid var(--line);background:var(--card)}.rm .ok{border-color:#30a46c}.rm .no{border-color:#e5484d}.rm ul{color:var(--dim);line-height:1.7}</style>`

func wmRemovePage(w http.ResponseWriter, r *http.Request) {
	msg := ""
	if r.Method == http.MethodPost {
		msg = wmRemoveHandle(r)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, wmPageHTML("Remove personal information - Webmaster tools", removeCSS+`<div class="wm rm"><h1>Remove personal information</h1>
<p class=lead>A page that shows personal data (a name, an address, a phone number or an email address) can be removed from Flowsearch here, with no account and no proof of ownership. It is hidden from the results, the API and the data dump, and its screenshot is deleted.</p>`+msg+`
<div class=panel><h2>Remove one page</h2>
<form method=post action=/webmaster/remove><input type=text name=url placeholder="https://example.com/page-with-your-details" aria-label="Address of the page" maxlength=500 required><button>Remove this page</button></form>
<ul><li>The page is checked right now: it has to show personal data, such as an email address, a phone number, a street address or the words of a legal or contact page. A page that is not on the web any more is removed as well.</li>
<li>Pages called <b>Impressum</b>, <b>Imprint</b> or <b>Legal notice</b> are never shown, so nothing has to be done for them.</li>
<li>For a page without personal data, or a whole site, the owner can verify the site in the <a href="/webmaster">webmaster tools</a> and remove it from there.</li>
<li>Everything else can be asked for at the address in the <a href="/impressum.txt">Impressum</a>.</li></ul></div></div>`))
}

// pageGone: the page is really not there (404, 410, or its host name does not exist); a refusal, a timeout or a server error is not that.
func pageGone(resp *http.Response, err error) bool {
	if err != nil {
		var dns *net.DNSError
		return errors.As(err, &dns) && dns.IsNotFound
	}
	return resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone
}

func wmRemoveHandle(r *http.Request) string {
	bad := func(m string) string { return `<div class="msg no">` + m + `</div>` }
	if wmLimited(r, 30) {
		return bad("Too many requests from this address. Please try again in an hour.")
	}
	raw := strings.TrimSpace(r.FormValue("url"))
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(raw) > 500 || net.ParseIP(u.Hostname()) != nil {
		return bad("That does not look like the address of a page. Use the full address, starting with https://")
	}
	if isPageRemoved(raw, "") {
		if legalNoticePage(raw, "") {
			return `<div class="msg ok">That page is an Impressum or legal notice page. Flowsearch never shows those, so there is nothing to remove.</div>`
		}
		return `<div class="msg ok">That page is already removed.</div>`
	}
	resp, err := safeClient.Get(raw)
	if pageGone(resp, err) {
		if resp != nil {
			resp.Body.Close()
		}
		// asked a second time: one bad answer must not take a page out of the results
		again, againErr := safeClient.Get(raw)
		if again != nil {
			again.Body.Close()
		}
		if pageGone(again, againErr) {
			removePage(raw)
			return `<div class="msg ok">That page is not on the web any more. It is removed from the Flowsearch results as well.</div>`
		}
		return bad("The page could not be checked just now. Please try again later.")
	}
	if err != nil || resp.StatusCode >= 400 {
		if resp != nil {
			resp.Body.Close()
		}
		return bad("The page could not be checked just now (it did not load, which does not mean that it is gone). Please try again later, or write to the address in the <a href=\"/impressum.txt\">Impressum</a>.")
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 600<<10))
	resp.Body.Close()
	n, found := piiSignals(html.UnescapeString(tagRe.ReplaceAllString(string(body), " ")))
	if n < 2 {
		return bad("This page does not look like it shows personal information, so it cannot be removed without proof of ownership. If the site is yours, verify it in the <a href=\"/webmaster\">webmaster tools</a> and remove the page there. Otherwise write to the address in the <a href=\"/impressum.txt\">Impressum</a>.")
	}
	removePage(raw)
	return `<div class="msg ok">Done. The page shows ` + html.EscapeString(strings.Join(found, ", ")) + `, and it is removed from the Flowsearch results, the API and the data dump. Its screenshot is deleted.</div>`
}

func init() { http.HandleFunc("/webmaster/remove", wmRemovePage) }
