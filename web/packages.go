package main

// The Packages tab: software packages from the public registries (npm, crates.io), kept in packages.jsonl on this server
// (filled by selfhost/p/packages_fetch.py, which searches the registries for chosen keywords and appends what it finds).
// A search in this tab only reads that file: nothing is asked from a registry when someone searches.
// One line per package: {"u":page,"t":name,"d":description,"v":latest version,"reg":"npm"|"crates","dl":downloads,"lic":licence,"date":"2006-01-02"}

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var packagesFile = fsData + "/packages.jsonl"

type pkgItem struct {
	U, T, D, V, Reg, Lic, Date string
	Dl                         int64
}

var (
	pkgMu    sync.Mutex
	pkgMtime time.Time
	pkgData  []pkgItem
)

// packageList reads the file again only when it has changed. A later line for the same package replaces the earlier one (a new version).
func packageList() []pkgItem {
	pkgMu.Lock()
	defer pkgMu.Unlock()
	st, err := os.Stat(packagesFile)
	if err != nil {
		return nil
	}
	if !st.ModTime().Equal(pkgMtime) {
		var out []pkgItem
		have := map[string]int{}
		if f, err := os.Open(packagesFile); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				var m map[string]json.RawMessage
				if json.Unmarshal(sc.Bytes(), &m) != nil {
					continue
				}
				var p pkgItem
				get := func(k string, v any) { json.Unmarshal(m[k], v) }
				get("u", &p.U)
				get("t", &p.T)
				get("d", &p.D)
				get("v", &p.V)
				get("reg", &p.Reg)
				get("lic", &p.Lic)
				get("date", &p.Date)
				get("dl", &p.Dl)
				if p.U == "" || p.T == "" {
					continue
				}
				if i, ok := have[p.U]; ok {
					out[i] = p
					continue
				}
				have[p.U] = len(out)
				out = append(out, p)
			}
			f.Close()
		}
		pkgData, pkgMtime = out, st.ModTime()
	}
	return pkgData
}

const pkgCSS = `<style>
.pk{padding:12px 14px;margin:0 0 12px;border:1px solid var(--line);border-radius:14px;background:var(--card)}
.pk h3{margin:0 0 4px;font-size:17px;line-height:1.3;font-weight:600;display:flex;gap:8px;flex-wrap:wrap;align-items:baseline}
.pk h3 a{color:var(--link);text-decoration:none}.pk h3 a:hover{text-decoration:underline}
.pk h3 small{font-size:12.5px;font-weight:400;color:var(--dim)}
.pk .rg{font-size:11.5px;padding:1px 9px;border-radius:99px;border:1px solid var(--line);color:var(--dim);font-weight:400}
.pk p{margin:0 0 8px;font-size:14px;line-height:1.5;color:var(--dim)}
.pkm{display:flex;gap:12px;flex-wrap:wrap;align-items:center;font-size:12.5px;color:var(--dim)}
.pkm b{color:var(--ink,inherit)}
.pkc{display:flex;gap:8px;align-items:center;margin-top:8px}
.pkc code{font-size:13px;padding:4px 9px;border-radius:8px;border:1px solid var(--line);overflow-x:auto;white-space:nowrap}
</style>`

func pkgInstall(p pkgItem) string {
	switch p.Reg {
	case "npm":
		return "npm install " + p.T
	case "crates":
		return "cargo add " + p.T
	case "pypi":
		return "pip install " + p.T
	}
	return ""
}

func pkgCard(p pkgItem) string {
	var b strings.Builder
	b.WriteString(`<article class=pk>`)
	fmt.Fprintf(&b, `<h3><a href="%s" rel="noopener noreferrer">%s</a>`, html.EscapeString(p.U), html.EscapeString(p.T))
	if p.V != "" {
		fmt.Fprintf(&b, `<small>%s</small>`, html.EscapeString(p.V))
	}
	fmt.Fprintf(&b, `<span class=rg>%s</span></h3>`, html.EscapeString(p.Reg))
	if p.D != "" {
		d := p.D
		if r := []rune(d); len(r) > 260 {
			d = string(r[:260]) + "…"
		}
		fmt.Fprintf(&b, `<p>%s</p>`, html.EscapeString(d))
	}
	b.WriteString(`<div class=pkm>`)
	if p.Dl > 0 {
		fmt.Fprintf(&b, `<span><b>%s</b> downloads</span>`, commas(int(p.Dl)))
	}
	if p.Lic != "" {
		fmt.Fprintf(&b, `<span>%s</span>`, html.EscapeString(p.Lic))
	}
	if p.Date != "" {
		fmt.Fprintf(&b, `<span>%s</span>`, html.EscapeString(p.Date))
	}
	b.WriteString(`</div>`)
	if c := pkgInstall(p); c != "" {
		fmt.Fprintf(&b, `<div class=pkc><code>%s</code></div>`, html.EscapeString(c))
	}
	b.WriteString(`</article>`)
	return b.String()
}

// apiPackages feeds the Packages tab of /live: the counts, the most downloaded packages and the newest lines of the file.
func apiPackages(w http.ResponseWriter, r *http.Request) {
	all := packageList()
	type item struct {
		U   string `json:"u"`
		T   string `json:"t"`
		V   string `json:"v"`
		Reg string `json:"reg"`
		Dl  int64  `json:"dl"`
	}
	mk := func(p pkgItem) item { return item{p.U, clip(p.T, 60), p.V, p.Reg, p.Dl} }
	npm, crates, pypi := 0, 0, 0
	clean := make([]pkgItem, 0, len(all))
	for _, p := range all {
		if adultText(p.T) || adultText(p.D) {
			continue
		}
		clean = append(clean, p)
		if p.Reg == "npm" {
			npm++
		} else if p.Reg == "crates" {
			crates++
		} else if p.Reg == "pypi" {
			pypi++
		}
	}
	recent := []item{}
	for i := len(clean) - 1; i >= 0 && len(recent) < 12; i-- {
		recent = append(recent, mk(clean[i]))
	}
	top := append([]pkgItem(nil), clean...)
	sort.SliceStable(top, func(i, j int) bool { return top[i].Dl > top[j].Dl })
	best := []item{}
	for i := 0; i < len(top) && i < 12 && top[i].Dl > 0; i++ {
		best = append(best, mk(top[i]))
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"total": len(clean), "npm": npm, "crates": crates, "pypi": pypi, "recent": recent, "top": best})
}

func packagesSearch(w http.ResponseWriter, r *http.Request, q string) {
	all := packageList()
	by := map[string]pkgItem{}
	items := make([]listItem, 0, len(all))
	for _, s := range all {
		if adultText(s.T) || adultText(s.D) {
			continue
		}
		items = append(items, listItem{s.U, s.T + " " + s.T + " " + s.Reg, s.D})
		by[s.U] = s
	}
	hits := matchItems(items, q)
	reg := r.URL.Query().Get("reg")
	if reg == "npm" || reg == "crates" || reg == "pypi" {
		kept := hits[:0]
		for _, h := range hits {
			if by[h.U].Reg == reg {
				kept = append(kept, h)
			}
		}
		hits = kept
	}
	if r.URL.Query().Get("sort") == "dl" {
		sort.SliceStable(hits, func(i, j int) bool { return by[hits[i].U].Dl > by[hits[j].U].Dl })
	}
	const per = 20
	pg, _ := strconv.Atoi(r.URL.Query().Get("p"))
	last := max(1, (len(hits)+per-1)/per)
	pg = min(max(pg, 1), last)
	var b strings.Builder
	b.WriteString(tabNav(q, "packages"))
	b.WriteString(pkgCSS)
	base := "/search?q=" + url.QueryEscape(q) + "&tab=packages"
	if len(hits) == 0 {
		fmt.Fprintf(&b, `<div class=empty><h2>No packages found for “%s”</h2><p>Flowsearch holds %s packages. Try fewer words.</p></div>`, html.EscapeString(q), commas(len(all)))
	} else {
		fmt.Fprintf(&b, `<p class=meta>%s packages from %s · <a href="%s&sort=dl">most downloaded first</a> · <a href="%s&reg=npm">npm</a> · <a href="%s&reg=crates">Rust (crates.io)</a> · <a href="%s&reg=pypi">Python (PyPI)</a> · <a href="%s">all</a></p>`, commas(len(hits)), commas(len(all)), base, base, base, base, base)
		for _, h := range hits[min((pg-1)*per, len(hits)):min(pg*per, len(hits))] {
			b.WriteString(pkgCard(by[h.U]))
		}
	}
	if last > 1 {
		extra := ""
		if reg == "npm" || reg == "crates" || reg == "pypi" {
			extra += "&reg=" + reg
		}
		if r.URL.Query().Get("sort") == "dl" {
			extra += "&sort=dl"
		}
		link := func(n int, text string) string {
			return fmt.Sprintf(`<a class=pbtn href="%s%s&p=%d">%s</a>`, base, extra, n, text)
		}
		b.WriteString(`<nav class=pager aria-label=Pages>`)
		if pg > 1 {
			b.WriteString(link(pg-1, "&larr;"))
		}
		fmt.Fprintf(&b, `<span>%d / %d</span>`, pg, last)
		if pg < last {
			b.WriteString(link(pg+1, "&rarr;"))
		}
		b.WriteString(`</nav>`)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page(q+" - Packages - Flowsearch", q, b.String()))
}
