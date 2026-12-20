// The privacy grades: no picture, only what uBlock Origin blocks on a page, before and after saying yes to its banner.
package main

import (
	"encoding/json"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"
)

// runs inside Firefox itself: notes every request that an add-on (here only uBlock Origin) stopped
const watchJS = `if (!window.__fsWatch) {
  window.__fsBlocked = new Map();  // channelId -> channel: whether it was stopped is looked at afterwards
  window.__fsWatch = {observe(subject) { try {
    const c = subject.QueryInterface(Ci.nsIHttpChannel);
    window.__fsBlocked.set(c.channelId, c);
  } catch (e) {} }};
  for (const t of ['http-on-opening-request', 'http-on-modify-request', 'http-on-stop-request', 'http-on-failed-opening-request']) Services.obs.addObserver(window.__fsWatch, t);
}`

// the requests of one tab (by the browser's number for it): which were stopped; they are forgotten afterwards
const stoppedJS = `const out = []; let total = 0;
for (const [id, c] of [...window.__fsBlocked]) { try {
  if (c.loadInfo.browsingContext?.top?.browserId !== arguments[0]) continue;
  window.__fsBlocked.delete(id); total++;
  // only what the add-on itself stopped: a request cancelled because the page reloaded has the same error code
  let byAddon = c.loadInfo.requestBlockingReason === Ci.nsILoadInfo.BLOCKING_REASON_EXTENSION_WEBREQUEST;
  if (!byAddon) try { byAddon = !!c.QueryInterface(Ci.nsIPropertyBag).getProperty('cancelledByExtension'); } catch (e) {}
  if (byAddon) out.push(c.URI.spec);
} catch (e) {} }
return [out, total];`

// the hosts the page's code names, fired or not: ad networks often show a robot nothing, but their code is still there
const namedJS = `const urls = [...document.querySelectorAll('script[src], iframe[src], iframe[data-src], img[data-src], link[rel~=preconnect], link[rel~=dns-prefetch], link[rel~=preload]')]
  .map(e => e.getAttribute('data-src') || e.src || e.href);
for (const t of document.querySelectorAll('script:not([src])')) if (!/json/.test(t.type)) urls.push(...(t.textContent.replace(/\\\//g, '/').match(/(?:https?:)?\/\/[a-z0-9.-]+\.[a-z]{2,}\/[^"'` + "`" + `\s<>()\\]*/gi) || []));
return [...new Set(urls.map(u => { try { return u ? new URL(u, location.href).href.slice(0, 600) : '' } catch (e) { return '' } }))].filter(u => u.startsWith('http')).slice(0, 600);`

// the sniffer says yes to cookie banners, to see what a visitor who agrees gets (the screenshot browser never does)
var acceptTexts = []string{"accept all", "accept all cookies", "accept", "accept cookies", "accept and close", "accept & close", "i accept", "agree", "i agree", "agree and close",
	"allow all", "allow all cookies", "got it", "consent and continue", "consent", "accept and continue", "agree and continue", "accept & continue", "agree & continue", "i consent", "yes, i agree", "alle akzeptieren", "akzeptieren", "alle cookies akzeptieren", "zustimmen", "einverstanden",
	"akzeptieren und weiter", "zustimmen und weiter", "einwilligen und weiter", "einwilligen", "alle einwilligen", "zaakceptuj wszystkie", "zaakceptuj wszystko", "akceptuję", "zgadzam się", "przejdź do serwisu",
	"zezwól na wszystkie", "akceptuj wszystkie", "tout accepter", "accepter et fermer", "aceptar todo", "accetta tutto"}

// the button itself is returned: it gets a real click from the driver (some banners ignore scripted ones)
const acceptJS = `const words = arguments[0];
const ids = ['#onetrust-accept-btn-handler', '#didomi-notice-agree-button', '#CybotCookiebotDialogBodyLevelButtonLevelOptinAllowAll', '.fc-cta-consent', '#L2AGLb',
  '[data-testid=uc-accept-all-button]', 'button.sp_choice_type_11', '.cc-allow', '.cky-btn-accept', '#cmplz-accept', '.cmplz-accept'];
const find = root => {
  for (const s of ids) for (const e of root.querySelectorAll(s)) if (e.getClientRects().length) return e; // a hidden one cannot be clicked
  for (const e of root.querySelectorAll('button, [role=button], input[type=button], input[type=submit]')) {
    const t = (e.innerText || e.value || '').trim().toLowerCase().replace(/\s+/g, ' ');
    if (words.includes(t) && e.getClientRects().length) return e;
  }
  for (const e of root.querySelectorAll('*')) if (e.shadowRoot) { const x = find(e.shadowRoot); if (x) return x; }
};
return find(document) || null;`

const framesJS = `return [...document.querySelectorAll('iframe')].filter(f => /sp_message|consent|privacy|cmp|cookie/i.test(f.id + ' ' + f.src + ' ' + f.title)).slice(0, 3);`

// chrome runs a script in the browser's own context (not in the page).
func chrome(s string, into any, script string, args ...any) error {
	if _, err := fox.wd("POST", s+"/moz/context", map[string]any{"context": "chrome"}); err != nil {
		return err
	}
	err := fox.run(s, into, script, args...)
	if _, e := fox.wd("POST", s+"/moz/context", map[string]any{"context": "content"}); err == nil {
		err = e
	}
	return err
}

func hosts(urls []string) []string {
	out := []string{}
	for _, raw := range urls {
		if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
			out = append(out, strings.ToLower(u.Hostname()))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func first[T any](list []T, n int) []T { return list[:min(len(list), n)] }

// inspect: what uBlock Origin blocked on the page in the current tab. A bot check or error page is not graded.
func inspect(s string, number any) (map[string]any, error) {
	final, err := fox.text("GET", s+"/url", nil)
	if err != nil {
		return nil, err
	}
	if !public(final) || !allowed(final) {
		return nil, refuse("the page led to one that must not be visited")
	}
	title, text, frame, err := look(s)
	if err != nil {
		return nil, err
	}
	seen := strings.ToLower(title + " " + text)
	if len([]rune(text)) < 1500 && (frame || anyOf(seen, checkPhrases) || anyOf(seen, errorPhrases)) {
		return nil, refuse("the page shows a bot check or an error: no grade")
	}
	var got []any
	if err := chrome(s, &got, stoppedJS, number); err != nil || len(got) != 2 {
		return nil, refuse("could not read what was blocked: %v", err)
	}
	list, _ := got[0].([]any)
	total, _ := got[1].(float64)
	stopped := []string{}
	for _, u := range list {
		if v, ok := u.(string); ok {
			stopped = append(stopped, v)
		}
	}
	say("requests: %.0f seen, %d blocked", total, len(stopped))
	var code []string
	if err := fox.run(s, &code, namedJS); err != nil {
		return nil, err
	}
	short := []string{}
	for _, u := range stopped {
		short = append(short, string(first([]rune(u), 600)))
	}
	slices.Sort(short)
	short = slices.Compact(short)
	return map[string]any{"blocked": len(stopped), "seen": int(math.Round(total)), "hosts": first(hosts(stopped), 200), "named": first(hosts(code), 300),
		"urls": first(short, 200), "codeurls": code}, nil
}

func gradeCheck(address string) error {
	if !public(address) {
		return refuse("not a public web address")
	}
	if !allowed(address) {
		return refuse("robots.txt does not allow the visit")
	}
	return nil
}

// press: a real click on the accept button of the current document or frame. True if there was one and it took.
func press(s string) (bool, error) {
	var button map[string]string
	if err := fox.run(s, &button, acceptJS, acceptTexts); err != nil {
		return false, err
	}
	for _, id := range button {
		if _, err := fox.wd("POST", s+"/element/"+id+"/click", map[string]any{}); err != nil {
			why := err.Error()
			if !strings.Contains(why, "discarded") && !strings.Contains(why, "no such window") { // those mean: the banner vanished on the click
				// covered or off screen for the driver: click it from the page instead
				if err := fox.run(s, nil, "arguments[0].scrollIntoView({block: 'center'}); arguments[0].click();", button); err != nil {
					say("accept: the click did not work: %.150s", err)
					return false, nil
				}
			}
		}
		return true, nil
	}
	return false, nil
}

// handledJS: Consent-O-Matic leaves its class names on a banner it has answered
const handledJS = `return !!document.querySelector('[class*=ConsentOMatic]');`

// handled: the add-on answered a banner in the page or in the banner's own frame.
func handled(s string) bool {
	var yes bool
	if fox.run(s, &yes, handledJS) != nil || yes {
		return yes
	}
	var frames []any
	if fox.run(s, &frames, framesJS) != nil {
		return false
	}
	for _, frame := range frames {
		if _, err := fox.wd("POST", s+"/frame", map[string]any{"id": frame}); err == nil {
			fox.run(s, &yes, handledJS)
		}
		fox.wd("POST", s+"/frame", map[string]any{"id": nil})
		if yes {
			break
		}
	}
	return yes
}

// accept presses the banner's "accept" button, in the page or in the banner's own frame.
func accept(s string) bool {
	found, err := press(s)
	var frames []any
	if err == nil && !found {
		err = fox.run(s, &frames, framesJS)
	}
	for _, frame := range frames {
		if err != nil || found {
			break
		}
		if _, err = fox.wd("POST", s+"/frame", map[string]any{"id": frame}); err == nil {
			found, err = press(s)
		}
		fox.wd("POST", s+"/frame", map[string]any{"id": nil})
	}
	if err != nil {
		say("accept: %.200v", err)
		return false
	}
	return found
}

type page struct {
	tab               string
	number            any
	arrived, scrolled time.Time
	looked, agreed    bool
	steps             int
	done              bool
}

// gradeTabs opens all pages at once, one tab each; a tab is read and closed a few seconds after its page has arrived,
// whatever the others are still doing.
func gradeTabs(urls []string) []answer {
	results := make([]answer, len(urls))
	for i := range results {
		results[i].err = refuse("browser failed")
	}
	err := func() error {
		s, err := fox.start()
		if err != nil {
			return err
		}
		fox.used += len(urls)
		home, err := fox.text("GET", s+"/window", nil)
		if err != nil {
			return err
		}
		if err := chrome(s, nil, "window.__fsBlocked.clear();"); err != nil {
			return err
		}
		pages := make([]page, len(urls))
		for i, u := range urls {
			p := &pages[i]
			if p.tab, err = fox.newTab(s); err != nil {
				return err
			}
			if err := chrome(s, &p.number, "return gBrowser.selectedBrowser.browserId;"); err != nil {
				return err
			}
			if _, err := fox.wd("POST", s+"/url", map[string]any{"url": u}); err != nil {
				return err
			}
		}
		end := time.Now().Add(28 * time.Second)
		for open := len(urls); open > 0; time.Sleep(200 * time.Millisecond) {
			late := time.Now().After(end)
			for i := range pages {
				p := &pages[i]
				if p.done {
					continue
				}
				seen, ready, err := visit(s, p, urls[i], late)
				if err != nil {
					if _, final := err.(no); !final {
						if !late {
							continue // in the middle of loading
						}
						err = refuse("browser failed (%v)", err)
					}
					results[i] = answer{err: err}
				} else if ready {
					data, err := json.Marshal(seen)
					results[i] = answer{data, err}
				} else {
					continue
				}
				p.done = true
				open--
				if err := fox.drop(s); err != nil { // this site is done: its tab goes
					return err
				}
			}
		}
		return fox.use(s, home)
	}()
	if err != nil {
		say("browser: %v", err)
		fox.close()
	}
	return results
}

// visit looks at one tab once; ready says that its page has been read.
func visit(s string, p *page, address string, late bool) (seen map[string]any, ready bool, err error) {
	if err = fox.use(s, p.tab); err != nil {
		return
	}
	if p.arrived.IsZero() {
		var there bool
		if err = fox.run(s, &there, loadedJS); err != nil {
			return
		}
		if there {
			p.arrived = time.Now()
		}
	}
	waited := time.Duration(0)
	if !p.arrived.IsZero() {
		waited = time.Since(p.arrived)
	}
	if !p.looked && waited >= 1500*time.Millisecond { // banners can be very late: keep looking for up to 18 seconds
		if handled(s) || accept(s) {
			p.looked, p.agreed = true, true
			time.Sleep(1500 * time.Millisecond) // the choice gets stored, then the page once more: many start their ads only then
			if _, err = fox.wd("POST", s+"/url", map[string]any{"url": address}); err != nil {
				return
			}
			p.arrived = time.Now() // now give the trackers time to start
		} else {
			giveUp := waited >= 10*time.Second
			if !giveUp && waited >= 4*time.Second {
				var frames []any
				if err = fox.run(s, &frames, framesJS); err != nil {
					return
				}
				giveUp = len(frames) == 0 // no banner frame in sight: do not wait
			}
			if giveUp {
				p.looked, p.arrived = true, time.Now().Add(-4*time.Second) // nothing to agree to: read it now
			}
		}
		if !late {
			return
		}
	}
	// trackers often come late; after "accept" many pages load themselves again, so longer then
	after := 3 * time.Second
	if p.agreed {
		after = 6 * time.Second
	}
	if !late {
		if p.arrived.IsZero() || !p.looked || time.Since(p.arrived) < after {
			return
		}
		// down the page in steps and back up: many ads only start once they come into view
		if p.steps < 10 {
			if time.Since(p.scrolled) >= 300*time.Millisecond {
				to := 0
				if p.steps < 8 {
					to = p.steps + 1
				}
				if err = fox.run(s, nil, "window.scrollTo(0, arguments[0] * Math.min(document.documentElement.scrollHeight, 20000) / 8)", to); err != nil {
					return
				}
				p.steps, p.scrolled = p.steps+1, time.Now()
			}
			return
		}
		if time.Since(p.scrolled) < 2*time.Second { // what the scrolling started gets a moment
			return
		}
	}
	if seen, err = inspect(s, p.number); err != nil {
		return
	}
	seen["accepted"] = p.agreed
	return seen, true, nil
}
