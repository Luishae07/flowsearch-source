package main

// POST /api/crawl-token: anybody can press a button on /crawling and get a contributor token for open crawling at once (no waiting for a person, no
// limit per visitor, no account). The web server asks the ingest to make the contributor (the ingest's admin call, with the main token that only this box
// knows) and passes the new token on; the token is shown once. Nothing about the visitor is stored: not the address, not a name.
// The contributor still has everything the ingest does to every contributor: only the sites of its ticket, a daily page limit, the first batches held
// back until a sample has been fetched again and matches, trust that falls when samples do not match.
// One protection for the whole server, not for a visitor: at most 60 tokens a minute for everybody together, so a flood of requests cannot fill the
// contributor list of the ingest (which also takes in the pages of all the other crawlers).

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	ctMu    sync.Mutex
	ctTimes []time.Time
)

func apiCrawlToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost || r.Header.Get("x-ff") != "1" {
		http.Error(w, `{"error":"POST from the page only"}`, http.StatusBadRequest)
		return
	}
	ctMu.Lock()
	now := time.Now()
	keep := ctTimes[:0]
	for _, t := range ctTimes {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	ctTimes = keep
	if len(ctTimes) >= 60 {
		ctMu.Unlock()
		w.Header().Set("Retry-After", "30")
		http.Error(w, `{"error":"A lot of people are asking for tokens right now. Try again in a minute."}`, http.StatusTooManyRequests)
		return
	}
	ctTimes = append(ctTimes, now)
	ctMu.Unlock()

	tb, err := os.ReadFile(fsSecrets + "/mysearch_token")
	if err != nil || len(tb) < 20 {
		http.Error(w, `{"error":"Tokens cannot be made right now."}`, http.StatusServiceUnavailable)
		return
	}
	rnd := make([]byte, 4)
	rand.Read(rnd)
	body, _ := json.Marshal(map[string]string{"name": "web-" + hex.EncodeToString(rnd)})
	req, _ := http.NewRequest("POST", "http://"+ingestLocal()+"/api/contribute/admin/create", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tb)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		http.Error(w, `{"error":"Tokens cannot be made right now."}`, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var out struct {
		Token string `json:"token"`
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode != 200 || json.Unmarshal(b, &out) != nil || !strings.HasPrefix(out.Token, "fsc_") {
		http.Error(w, `{"error":"Tokens cannot be made right now."}`, http.StatusBadGateway)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"token": out.Token, "server": "https://ingest.flowsearch.org"})
}

func ingestLocal() string { return "127.0.0.1:8811" }

func init() { http.HandleFunc("/api/crawl-token", apiCrawlToken) }

// the box at the top of /crawling
const crawlTokenBox = `<div id=ctbox style="margin:0 0 22px;padding:18px 20px;border:1px solid rgba(127,127,127,.35);border-radius:16px">
<b style="font-size:17px">Get your token now</b>
<p style="margin:6px 0 12px;opacity:.8">One click. No account, no waiting. The token is shown once, so copy it.</p>
<button id=ctbtn type=button style="padding:11px 24px;border:0;border-radius:999px;background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff);font:inherit;font-weight:700;cursor:pointer">Get a token</button>
<div id=ctout style="margin-top:14px"></div></div>
<script>(function(){
var b=document.getElementById('ctbtn'),o=document.getElementById('ctout');
b.onclick=function(){
  b.disabled=true;o.textContent='Making your token ...';
  fetch('/api/crawl-token',{method:'POST',headers:{'x-ff':'1'}}).then(function(r){return r.json().then(function(j){return {ok:r.ok,j:j}})}).then(function(x){
    b.disabled=false;
    if(!x.ok){o.textContent=x.j.error||'It did not work. Try again in a minute.';return}
    var t=x.j.token;
    o.innerHTML='<p style="margin:0 0 6px">Your token:</p><pre id=cttok style="margin:0 0 10px;padding:12px 14px;border-radius:10px;background:rgba(127,127,127,.15);overflow-x:auto;white-space:pre-wrap;word-break:break-all"></pre><button id=ctcopy type=button style="padding:8px 18px;border:1px solid rgba(127,127,127,.5);border-radius:999px;background:none;color:inherit;font:inherit;cursor:pointer">Copy</button><p style="margin:12px 0 4px">Then run <code>python3 start.py</code>, choose <b>2</b>, and enter the server <code>https://ingest.flowsearch.org</code> with this token.</p>';
    document.getElementById('cttok').textContent=t;
    document.getElementById('ctcopy').onclick=function(){try{navigator.clipboard.writeText(t);this.textContent='Copied'}catch(e){}};
  }).catch(function(){b.disabled=false;o.textContent='It did not work. Try again in a minute.'});
};
})();</script>`
