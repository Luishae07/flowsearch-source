// Taking the pictures. Headless Firefox asks for the dark colour scheme. Cookie banners are refused or hidden; the
// screenshot browser never accepts anything. A page that shows a bot check is left alone: the picture the page offers for
// previews (og:image) is used instead, if it can be had. The result is JPEG XL, at most 720 pixels wide.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"
)

// buttons that refuse, by their exact text (never an "accept" button)
var refuseTexts = []string{"reject all", "reject", "decline", "decline all", "refuse all", "only necessary", "necessary only",
	"use necessary cookies only", "only essential cookies", "no thanks, only essential cookies",
	"continue without accepting", "alle ablehnen", "ablehnen", "nur notwendige", "nur erforderliche",
	"nur essenzielle cookies", "ohne einwilligung fortfahren", "tout refuser", "continuer sans accepter",
	"rechazar todo", "rifiuta tutto", "alles weigeren"}

var refuseIDs = []string{"#onetrust-reject-all-handler", "#CybotCookiebotDialogBodyButtonDecline", ".cc-deny", "#didomi-notice-disagree-button",
	".cky-btn-reject", "#cmplz-deny", ".cmplz-deny"}

// banners that are simply hidden when there was no button to refuse them
var hide = []string{"#onetrust-consent-sdk", "#CybotCookiebotDialog", "#usercentrics-root", "#usercentrics-cmp-ui", ".cc-window",
	"#didomi-host", ".cky-consent-container", "#cmplz-cookiebanner-container", "#cookie-banner", ".cookie-banner",
	"#cookie-notice", ".cookie-notice", "#cookieConsent", ".cookie-consent", "[id^=sp_message_container]",
	".qc-cmp2-container", "#BorlabsCookieBox", "#truste-consent-track"}

var checkPhrases = []string{"just a moment", "attention required", "verify you are human", "verifying you are human", "are you a robot",
	"unusual traffic", "performing security verification", "sorry, you have been blocked", "solve this captcha",
	"checking your browser"}

var errorPhrases = []string{"too many requests", "error 429", "429 error", "rate limit exceeded", "rate limited", "403 forbidden", "access denied",
	"502 bad gateway", "503 service", "504 gateway", "error 1015", "request blocked"}

const cleanJS = `const [texts, ids, hide] = arguments; let refused = 0, hidden = 0;
for (const s of ids) { const e = document.querySelector(s); if (e) { e.click(); refused++; break; } }
if (!refused) for (const e of document.querySelectorAll('button, a[role=button], input[type=button]')) {
  const t = (e.innerText || e.value || '').trim().toLowerCase();
  if (!texts.includes(t)) continue;
  const box = e.closest('[id*=cookie i], [class*=cookie i], [id*=consent i], [class*=consent i], [role=dialog]');
  if (box) { e.click(); refused++; break; }
}
for (const s of hide) for (const e of document.querySelectorAll(s)) { e.style.setProperty('display', 'none', 'important'); hidden++; }
return [refused, hidden];`

const lookJS = `return [document.title, (document.body ? document.body.innerText : '').slice(0, 4000),
  !!document.querySelector('iframe[src*="challenges.cloudflare.com"], iframe[src*="recaptcha"], iframe[src*="hcaptcha"], #challenge-form')];`

const loadedJS = "return location.href != 'about:blank' && document.readyState != 'loading'"

// shot is what the browser made of one address: a picture, a reason why there is none yet, or a final refusal.
type shot struct {
	data []byte
	why  string
	err  error
}

func anyOf(text string, phrases []string) bool {
	return slices.ContainsFunc(phrases, func(p string) bool { return strings.Contains(text, p) })
}

// look reads the title, the first text and whether a bot-check frame is there.
func look(s string) (title, text string, frame bool, err error) {
	var v []any
	if err = fox.run(s, &v, lookJS); err != nil || len(v) != 3 {
		return
	}
	title, _ = v[0].(string)
	text, _ = v[1].(string)
	frame, _ = v[2].(bool)
	return
}

// photograph takes the page in the current tab.
func photograph(s string) shot {
	final, err := fox.text("GET", s+"/url", nil)
	if err != nil {
		return shot{err: err}
	}
	out, err := optedOut(final)
	if err != nil {
		return shot{err: refuse("%v", err)}
	}
	if !public(final) || out || !allowed(final) {
		return shot{err: refuse("the page led to one that must not be photographed")}
	}
	var said string
	if err := fox.run(s, &said, "return [...document.querySelectorAll('meta[name=robots i], meta[name=googlebot i]')].map(m => m.content).join(',')"); err != nil {
		return shot{err: err}
	}
	if word := noWord(said); word != "" {
		return shot{err: refuse("the site says %s: no picture", word)}
	}
	title, text, frame, err := look(s)
	if err != nil {
		return shot{err: err}
	}
	seen := strings.ToLower(title + " " + text)
	short := len([]rune(text)) < 1500
	if short && anyOf(seen, errorPhrases) {
		return shot{err: refuse("the page shows an error: no picture")}
	}
	if short && (frame || anyOf(seen, checkPhrases)) {
		return shot{why: "bot check"}
	}
	var counts []int
	if err := fox.run(s, &counts, cleanJS, refuseTexts, refuseIDs, hide); err != nil {
		return shot{err: err}
	}
	time.Sleep(700 * time.Millisecond)
	if len(counts) == 2 {
		say("cookie banner: %d refused, %d hidden", counts[0], counts[1])
	}
	var all string
	if err := fox.run(s, &all, "return document.title + ' ' + (document.body ? document.body.innerText : '')"); err != nil {
		return shot{err: err}
	}
	if showsMine(all) {
		return shot{err: refuse("the page shows an IP address: no picture")} // ours
	}
	picture, err := fox.text("GET", s+"/screenshot", nil)
	if err != nil {
		return shot{err: err}
	}
	data, err := base64.StdEncoding.DecodeString(picture)
	if err != nil {
		return shot{err: err}
	}
	return shot{data: data, why: "dark browser"}
}

func failed(err error) bool {
	_, final := err.(no)
	return err != nil && !final
}

// browserMany loads the pages side by side, one tab each.
func browserMany(urls []string) []shot {
	results := make([]shot, len(urls))
	for i := range results {
		results[i] = shot{why: "browser failed"}
	}
	broken := false
	err := func() error {
		t := time.Now()
		s, err := fox.start()
		if err != nil {
			return err
		}
		t = step("browser ready", t)
		fox.used += len(urls)
		home, err := fox.text("GET", s+"/window", nil)
		if err != nil {
			return err
		}
		var tabs []string
		for _, u := range urls {
			tab, err := fox.newTab(s)
			if err != nil {
				return err
			}
			if _, err := fox.wd("POST", s+"/url", map[string]any{"url": u}); err != nil { // returns at once: the pages load together
				return err
			}
			tabs = append(tabs, tab)
		}
		end := time.Now().Add(12 * time.Second) // a page still loading after this is photographed as it is
		waiting := slices.Clone(tabs)
		for len(waiting) > 0 && time.Now().Before(end) {
			waiting = slices.DeleteFunc(waiting, func(tab string) bool {
				var there bool
				return fox.use(s, tab) == nil && fox.run(s, &there, loadedJS) == nil && there
			})
			time.Sleep(300 * time.Millisecond)
		}
		t = step("loading", t)
		time.Sleep(1200 * time.Millisecond) // let them draw
		t = step("drawing", t)
		for i, tab := range tabs {
			if err := fox.use(s, tab); err != nil {
				results[i], broken = shot{why: "browser failed (" + err.Error() + ")"}, true
			} else {
				time.Sleep(300 * time.Millisecond)
				results[i] = photograph(s)
				if failed(results[i].err) {
					results[i], broken = shot{why: "browser failed (" + results[i].err.Error() + ")"}, true
				}
			}
			t = step("checks and picture", t)
			if fox.drop(s) != nil {
				broken = true
			}
		}
		return fox.use(s, home)
	}()
	if err != nil {
		say("browser: %v", err)
		broken = true
	}
	if broken {
		fox.close() // something broke: the next pages get a fresh browser
	}
	return results
}

// shrink: at most 720 pixels wide, as JPEG XL (or PNG for the web server, which encodes it itself). Done in here, inside
// the cage, because the picture may come from a stranger.
func shrink(data []byte, form string) ([]byte, error) {
	kind := isPicture(data)
	if kind == "" {
		return nil, refuse("not a picture")
	}
	through := func(in []byte, name string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c := exec.CommandContext(ctx, name, args...)
		c.Stdin = bytes.NewReader(in)
		out, err := c.Output()
		if err != nil {
			return nil, refuse("%s failed: %v", name, err)
		}
		return out, nil
	}
	small, err := through(data, "magick", kind+":-[0]", "-resize", "720x>", "-strip", "png:-")
	if err != nil || form == "png" {
		return small, err
	}
	return through(small, "cjxl", "-", "-", "-d", "1.0", "--quiet")
}

// finish makes the browser's result into the answer, with the page's own preview picture where a wall stood.
func finish(url string, r shot, form string) ([]byte, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.data == nil {
		say("%s: trying the page's own preview picture", r.why)
		data, err := ownPicture(url)
		if err != nil {
			return nil, refuse("no picture: show the title card (%v)", err)
		}
		if data == nil {
			return nil, refuse("no picture: show the title card")
		}
		r = shot{data: data, why: "the page's own preview picture"}
	}
	say("from: %s", r.why)
	return shrink(r.data, form)
}

type answer struct {
	data []byte
	err  error
}

// takeMany gives for every address the picture, or why there is none.
func takeMany(urls []string, form string) []answer {
	answers := make([]answer, len(urls))
	if grade {
		var load []int
		for i, u := range urls {
			if answers[i].err = gradeCheck(u); answers[i].err == nil {
				load = append(load, i)
			}
		}
		if len(load) > 0 {
			for k, r := range gradeTabs(pick(urls, load)) {
				answers[load[k]] = r
			}
		}
		return answers
	}
	t := time.Now()
	results := make([]shot, len(urls))
	walled := make([]bool, len(urls))
	var wait sync.WaitGroup
	for i, u := range urls {
		wait.Go(func() { walled[i], results[i].err = checkFirst(u) })
	}
	wait.Wait()
	step("robots.txt and address checks", t)
	var load []int
	for i := range urls {
		if results[i].err != nil {
			continue
		}
		if walled[i] {
			results[i].why = "the site refused (403)"
		} else {
			load = append(load, i)
		}
	}
	if len(load) > 0 {
		for k, r := range browserMany(pick(urls, load)) {
			i := load[k]
			if len(load) > 1 && r.err == nil && strings.HasPrefix(r.why, "browser failed") {
				r = browserMany([]string{urls[i]})[0] // once more, alone
			}
			results[i] = r
		}
	}
	for i, u := range urls {
		answers[i].data, answers[i].err = finish(u, results[i], form)
	}
	return answers
}

func pick(all []string, which []int) (out []string) {
	for _, i := range which {
		out = append(out, all[i])
	}
	return
}
