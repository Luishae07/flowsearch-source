package main

// Only a person's browser may ask for a new screenshot (POST /api/retake and POST /screenshots/page). A request must
//   * come from our own page (Sec-Fetch-Site: same-origin, which browsers set themselves),
//   * not name itself a bot, a headless browser or a program,
//   * carry a ticket: a small proof of work from /api/shot-ticket, tied to the address, used once, 5 minutes long.
// The pages do the ticket by themselves (shotJS); a browser steered by a program (navigator.webdriver) is turned away there.
// Hosting networks are kept out in front of this by the firewall rule.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func shotBrowser(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") != "same-origin" {
		return false
	}
	ua := strings.ToLower(r.UserAgent())
	if !strings.HasPrefix(ua, "mozilla/") {
		return false
	}
	for _, w := range []string{"bot", "spider", "crawl", "headless", "python", "curl", "wget", "http-client", "phantom", "selenium", "puppeteer", "playwright"} {
		if strings.Contains(ua, w) {
			return false
		}
	}
	return true
}

// shotPass: this POST may start a screenshot. The ticket is used up by this call.
func shotPass(r *http.Request) bool {
	if !shotBrowser(r) {
		log.Printf("shot refused: not our page or not a browser (Sec-Fetch-Site %q)", r.Header.Get("Sec-Fetch-Site"))
		botNote("asked for a screenshot as a program", r)
		return false
	}
	t := strings.Split(r.Header.Get("X-Shot-Ticket"), "|")
	if len(t) != 3 || !powSolved("shot|"+powKey(r), t[0], t[1], t[2]) {
		log.Printf("shot refused: ticket missing or wrong (parts %d; too old, or the address changed in between)", len(t))
		botNote("asked for a screenshot without a ticket", r)
		return false
	}
	powMu.Lock()
	defer powMu.Unlock()
	if _, used := powSpent[t[0]]; used {
		log.Print("shot refused: ticket already used")
		return false
	}
	powSpent[t[0]] = time.Now()
	return turnstileOK(r)
}

// shotRepeat: a good ticket that has already been used, so this is a second copy of a request. It never starts anything.
func shotRepeat(r *http.Request) bool {
	t := strings.Split(r.Header.Get("X-Shot-Ticket"), "|")
	if !shotBrowser(r) || len(t) != 3 || !powSolved("shot|"+powKey(r), t[0], t[1], t[2]) {
		return false
	}
	powMu.Lock()
	defer powMu.Unlock()
	_, used := powSpent[t[0]]
	return used
}

// turnstileOK asks Cloudflare whether the Turnstile answer sent with the request is good. Without the secret, or when
// Cloudflare does not answer, no screenshot is started.
func turnstileOK(r *http.Request) bool {
	token := r.Header.Get("X-Turnstile")
	secret, err := os.ReadFile("/srv/secrets/turnstile_secret")
	if err != nil || token == "" || len(token) > 2048 {
		log.Printf("shot refused: no Turnstile answer (answer length %d, secret read: %v)", len(token), err == nil)
		botNote("asked for a screenshot without passing the challenge", r)
		return false
	}
	form := url.Values{"secret": {strings.TrimSpace(string(secret))}, "response": {token}}
	if ip := r.Header.Get("Cf-Connecting-Ip"); ip != "" {
		form.Set("remoteip", ip)
	}
	client := http.Client{Timeout: 15 * time.Second}
	res, err := client.PostForm("https://challenges.cloudflare.com/turnstile/v0/siteverify", form)
	if err != nil {
		log.Printf("turnstile: %v", err)
		return false
	}
	defer res.Body.Close()
	var out struct {
		Success bool     `json:"success"`
		Action  string   `json:"action"`
		Errors  []string `json:"error-codes"`
	}
	if json.NewDecoder(res.Body).Decode(&out) != nil || !out.Success || out.Action != "screenshot" {
		log.Printf("turnstile: refused %v", out.Errors)
		return false
	}
	return true
}

func shotTicket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !shotBrowser(r) {
		http.Error(w, "no", http.StatusForbidden)
		return
	}
	rnd := make([]byte, 9)
	rand.Read(rnd)
	puzzle := fmt.Sprintf("%d.%d.%s", time.Now().Unix(), powBaseBits, hex.EncodeToString(rnd))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"c": puzzle, "m": powSign(puzzle, "shot|"+powKey(r)), "need": powBaseBits})
}

func init() { http.HandleFunc("/api/shot-ticket", shotTicket) }

// shotJS wraps fetch: before a POST that starts a screenshot it gets a ticket and solves it.
const shotJS = `<script>(()=>{const f=window.fetch;` +
	// Cloudflare Turnstile: loaded only when a screenshot is asked for
	`const ts=()=>new Promise((ok,no)=>{const go=()=>{const d=document.createElement('div');d.style.cssText='position:fixed;right:16px;bottom:16px;z-index:2147483647';document.body.appendChild(d);` +
	`turnstile.render(d,{sitekey:'0x4AAAAAAGkIongJKTRGxcFJ',action:'screenshot',theme:'dark',callback:t=>{ok(t);setTimeout(()=>d.remove(),800)},'error-callback':()=>{d.remove();no(new Error('challenge'))}})};` +
	`if(window.turnstile)return go();const s=document.createElement('script');s.src='https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit';s.onload=go;s.onerror=no;document.head.appendChild(s)});` +
	`window.fetch=async(u,o)=>{if(o&&o.method==='POST'&&/^\/(api\/retake|api\/resniff|screenshots\/page)/.test(String(u))){` +
	`if(navigator.webdriver)return new Response('{"state":"failed","message":"Programs cannot ask for screenshots."}',{status:403});` +
	`const t=await(await f('/api/shot-ticket')).json(),e=new TextEncoder();let n=0;for(;;n+=256){const h=await Promise.all(Array.from({length:256},(_,i)=>crypto.subtle.digest('SHA-256',e.encode(t.c+':'+(n+i)))));` +
	`const i=h.findIndex(x=>Math.clz32(new DataView(x).getUint32(0))>=t.need);if(i>=0){n+=i;break}}o=Object.assign({},o,{headers:{'X-Shot-Ticket':t.c+'|'+t.m+'|'+n,'X-Turnstile':await ts()}})}return f(u,o)}})();</script>`
