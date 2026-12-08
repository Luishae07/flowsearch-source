package main

// domains.flowsearch.org: "where to buy this domain, and what it really costs".
//
//   GET /api/v1/domains/check?name=myproject&tlds=com,org,dev   ->
//       {"name":"myproject","results":[{"tld":"com","domain":"myproject.com","status":"free|taken|unknown","guess":false,
//         "offers":[{"registrar":"Porkbun","first":11.81,"renew":11.81,"currency":"USD","url":"https://..."}]}],"prices_at":"2026-11-12T10:00:00Z"}
//
// Free or taken comes from the registries' own open RDAP servers (the list of which server answers for which ending is IANA's open bootstrap file), with a
// DNS check as a fallback for endings without RDAP. The search runs on THIS server, so the name somebody is thinking about never reaches a registry together
// with their address. Prices come from registrars that publish their price list openly with no key (today: Porkbun, https://porkbun.com), refreshed every six
// hours, kept in <data>/domain_prices.json. "free" means the registry has no record; premium or reserved names can still cost more or be blocked, so the
// page sends people to the registrar, which has the last word. No affiliate links.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type domPrice struct {
	First float64 `json:"first"`
	Renew float64 `json:"renew"`
}

type domRegistrar struct {
	Name   string
	Search func(domain string) string // the registrar's own page for this domain
}

var domRegistrars = map[string]domRegistrar{
	"Porkbun": {"Porkbun", func(d string) string { return "https://porkbun.com/checkout/search?q=" + d }},
}

var domTLDs = map[string]bool{}

func init() {
	for _, t := range strings.Fields("com org net io dev app de eu co xyz info me ai tech online site shop store blog cloud one fr nl be ch at uk co.uk tv fm sh cc pro club live news page link top art design studio space fun world life today digital email network software tools wiki zone website media ninja guru expert solutions group team chat games gg ly so gl") {
		domTLDs[t] = true
	}
	http.HandleFunc("/api/v1/domains/check", apiDomainsCheck)
	if b, err := os.ReadFile(domPricesPath()); err == nil {
		var f struct {
			At     time.Time                      `json:"at"`
			Prices map[string]map[string]domPrice `json:"prices"`
		}
		if json.Unmarshal(b, &f) == nil {
			domMu.Lock()
			domPrices, domPricesAt = f.Prices, f.At
			domMu.Unlock()
		}
	}
}

var (
	domMu       sync.Mutex
	domPrices   map[string]map[string]domPrice // registrar -> ending -> price
	domPricesAt time.Time
	domRDAP     map[string]string // ending -> RDAP base address
	domRDAPAt   time.Time
	domCache    = map[string]domResult{}
	nameRe      = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
)

func domPricesPath() string { return fsData + "/domain_prices.json" }

type domOffer struct {
	Registrar string  `json:"registrar"`
	First     float64 `json:"first"`
	Renew     float64 `json:"renew"`
	Currency  string  `json:"currency"`
	URL       string  `json:"url"`
}

type domResult struct {
	TLD    string     `json:"tld"`
	Domain string     `json:"domain"`
	Status string     `json:"status"`
	Guess  bool       `json:"guess,omitempty"` // free was worked out from DNS only
	Offers []domOffer `json:"offers"`
	at     time.Time
}

// refreshPrices loads Porkbun's open price list (at most every six hours)
func refreshPrices() {
	domMu.Lock()
	fresh := time.Since(domPricesAt) < 6*time.Hour && len(domPrices) > 0
	domMu.Unlock()
	if fresh {
		return
	}
	req, _ := http.NewRequest("POST", "https://api.porkbun.com/api/json/v3/pricing/get", nil)
	req.Header.Set("User-Agent", "flowsearch-domains (open source search engine)")
	resp, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	var d struct {
		Status  string `json:"status"`
		Pricing map[string]struct {
			Registration string `json:"registration"`
			Renewal      string `json:"renewal"`
		} `json:"pricing"`
	}
	if json.Unmarshal(b, &d) != nil || d.Status != "SUCCESS" || len(d.Pricing) == 0 {
		return
	}
	m := map[string]domPrice{}
	for t, p := range d.Pricing {
		f, e1 := strconv.ParseFloat(p.Registration, 64)
		r, e2 := strconv.ParseFloat(p.Renewal, 64)
		if e1 == nil && e2 == nil {
			m[t] = domPrice{f, r}
		}
	}
	now := time.Now()
	domMu.Lock()
	domPrices, domPricesAt = map[string]map[string]domPrice{"Porkbun": m}, now
	out, _ := json.Marshal(map[string]any{"at": now, "prices": domPrices})
	domMu.Unlock()
	os.WriteFile(domPricesPath()+".tmp", out, 0o644)
	os.Rename(domPricesPath()+".tmp", domPricesPath())
}

// rdapBase finds the RDAP server of an ending in IANA's open bootstrap list (refreshed daily)
func rdapBase(tld string) string {
	domMu.Lock()
	ok := time.Since(domRDAPAt) < 24*time.Hour && domRDAP != nil
	domMu.Unlock()
	if !ok {
		req, _ := http.NewRequest("GET", "https://data.iana.org/rdap/dns.json", nil)
		req.Header.Set("User-Agent", "flowsearch-domains (open source search engine)")
		if resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req); err == nil {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			resp.Body.Close()
			var f struct {
				Services [][][]string `json:"services"`
			}
			if json.Unmarshal(b, &f) == nil {
				m := map[string]string{}
				for _, s := range f.Services {
					if len(s) == 2 && len(s[1]) > 0 {
						for _, t := range s[0] {
							m[strings.ToLower(t)] = s[1][0]
						}
					}
				}
				domMu.Lock()
				domRDAP, domRDAPAt = m, time.Now()
				domMu.Unlock()
			}
		}
	}
	domMu.Lock()
	defer domMu.Unlock()
	last := tld
	if i := strings.LastIndex(tld, "."); i >= 0 { // "co.uk" is answered by the server of "uk"
		last = tld[i+1:]
	}
	return domRDAP[last]
}

func checkOne(name, tld string) domResult {
	domain := name + "." + tld
	key := domain
	domMu.Lock()
	if c, ok := domCache[key]; ok && time.Since(c.at) < 10*time.Minute {
		domMu.Unlock()
		return c
	}
	if len(domCache) > 3000 {
		domCache = map[string]domResult{}
	}
	domMu.Unlock()
	r := domResult{TLD: tld, Domain: domain, Status: "unknown", Offers: []domOffer{}, at: time.Now()}
	if base := rdapBase(tld); base != "" {
		req, _ := http.NewRequest("GET", strings.TrimRight(base, "/")+"/domain/"+domain, nil)
		req.Header.Set("User-Agent", "flowsearch-domains (open source search engine)")
		req.Header.Set("Accept", "application/rdap+json, application/json")
		if resp, err := (&http.Client{Timeout: 7 * time.Second}).Do(req); err == nil {
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			switch resp.StatusCode {
			case 200:
				r.Status = "taken"
			case 404:
				r.Status = "free"
			}
		}
	}
	if r.Status == "unknown" { // no RDAP server, or it did not answer: ask the DNS if the name has name servers
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		ns, err := net.DefaultResolver.LookupNS(ctx, domain)
		cancel()
		if err == nil && len(ns) > 0 {
			r.Status = "taken"
		} else if de, ok := err.(*net.DNSError); ok && de.IsNotFound {
			r.Status, r.Guess = "free", true
		}
	}
	domMu.Lock()
	for reg, prices := range domPrices {
		if p, ok := prices[tld]; ok {
			rg := domRegistrars[reg]
			r.Offers = append(r.Offers, domOffer{Registrar: rg.Name, First: p.First, Renew: p.Renew, Currency: "USD", URL: rg.Search(domain)})
		}
	}
	domCache[key] = r
	domMu.Unlock()
	sort.Slice(r.Offers, func(i, j int) bool {
		return r.Offers[i].First+2*r.Offers[i].Renew < r.Offers[j].First+2*r.Offers[j].Renew
	})
	return r
}

func apiDomainsCheck(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	name := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("name")))
	if !nameRe.MatchString(name) {
		apiErr(w, 400, "bad_name", "use letters, digits and hyphens only (no spaces, no dot), 1 to 63 characters")
		return
	}
	var tlds []string
	for _, t := range strings.Split(r.URL.Query().Get("tlds"), ",") {
		if t = strings.ToLower(strings.TrimSpace(t)); domTLDs[t] {
			tlds = append(tlds, t)
		}
	}
	if len(tlds) == 0 || len(tlds) > 30 {
		apiErr(w, 400, "bad_tlds", "tlds=com,org,... (1 to 30 known endings)")
		return
	}
	if !mapsRate(r, 40) {
		apiErr(w, 429, "slow_down", "too many searches; please wait a moment")
		return
	}
	refreshPrices()
	out := make([]domResult, len(tlds))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10)
	for i, t := range tlds {
		wg.Add(1)
		go func(i int, t string) {
			defer wg.Done()
			sem <- struct{}{}
			out[i] = checkOne(name, t)
			<-sem
		}(i, t)
	}
	wg.Wait()
	domMu.Lock()
	at := domPricesAt
	domMu.Unlock()
	apiOut(w, r, 0, map[string]any{"name": name, "results": out, "prices_at": at.UTC().Format(time.RFC3339), "note": fmt.Sprintf("%d endings", len(out))})
}
