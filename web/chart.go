package main

// /chart: searches and the bot wave, live. The numbers come from Cloudflare's analytics (search pages and search API;
// Cloudflare samples, so they are close, not exact): botchart.py fetches them every 5 minutes into a file. Only totals.

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type chartRow struct {
	label                           string
	blocked, grass, other, answered int
}

func (r chartRow) total() int { return r.blocked + r.grass + r.other + r.answered }

type chartWord struct {
	W string
	N int
}

type chartData struct {
	Updated int64       `json:"updated"`
	Good    []chartWord `json:"good"` // verified bots and their requests of the last 24 hours
	What    *struct {
		Total, Site  int
		Words, Sites []chartWord
	} `json:"what"`
	Hours   []struct {
		T, B, G, E, A int64
	} `json:"hours"`
	Days map[string]struct{ B, G, E, A int } `json:"days"`
}

// the moments the defences changed, drawn into the hourly chart while they are in its 23 hours
var chartEvents = []struct {
	at   string
	text string
}{{"2026-12-04T13:45:00+01:00", "13:45 bot-like searches blocked"}, {"2026-12-04T15:43:00+01:00", "15:43 check for everyone"}, {"2026-12-04T20:30:00+01:00", "20:30 grass for two networks"}}

func chartRead() (d chartData, hours, days []chartRow, marks []chartMark, ok bool) {
	b, err := os.ReadFile(fsData + "/botchart/data.json")
	if err != nil || json.Unmarshal(b, &d) != nil || len(d.Hours) == 0 {
		return d, nil, nil, nil, false
	}
	zone, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		zone = time.UTC
	}
	for i, h := range d.Hours {
		hours = append(hours, chartRow{time.Unix(h.T, 0).In(zone).Format("15"), int(h.B), int(h.G), int(h.E), int(h.A)})
		for _, ev := range chartEvents {
			if at, err := time.Parse(time.RFC3339, ev.at); err == nil && at.Unix() >= h.T && at.Unix() < h.T+3600 && i > 3 {
				marks = append(marks, chartMark{i, float64(at.Unix()-h.T) / 3600, ev.text})
			}
		}
	}
	keys := make([]string, 0, len(d.Days))
	for k := range d.Days {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(keys) > 12 {
		keys = keys[len(keys)-12:]
	}
	for _, k := range keys {
		label := k
		if t, err := time.Parse("2006-01-02", k); err == nil {
			label = t.Format("2 Jan")
		}
		v := d.Days[k]
		days = append(days, chartRow{label, v.B, v.G, v.E, v.A})
	}
	return d, hours, days, marks, true
}

// niceStep: a round distance between the grid lines, so that there are at most six
func niceStep(rows []chartRow) int {
	most := 1
	for _, r := range rows {
		most = max(most, r.total())
	}
	for unit := 1; ; unit *= 10 {
		for _, s := range []int{1, 2, 5} {
			if most/(s*unit) < 6 {
				return s * unit
			}
		}
	}
}

// a moment drawn into a chart: which column, how far into it (0 to 1), and what happened
type chartMark struct {
	column int
	into   float64
	text   string
}

var chartNames = [4]string{"Blocked or check not passed", "Sent to touch grass", "Puzzle shown, errors, gave up", "Answered"}
var chartVars = [4]string{"var(--cb)", "var(--cg)", "var(--ce)", "var(--ca)"}

func shortNum(v int) string {
	if v >= 10000 {
		return fmt.Sprintf("%dk", (v+500)/1000)
	}
	if v >= 1000 {
		return fmt.Sprintf("%.1fk", float64(v)/1000)
	}
	return fmt.Sprint(v)
}

func chartSVG(rows []chartRow, title, unit string, step int, marks []chartMark) string {
	const w, h, left, bottom, top = 920, 380, 48, 30, 58
	most := 1
	for _, r := range rows {
		most = max(most, r.total())
	}
	ceil := (most*108/100/step + 1) * step
	y := func(v int) float64 { return float64(h-bottom) - float64(v)*float64(h-bottom-top)/float64(ceil) }
	slot := float64(w-left) / float64(len(rows))
	var b strings.Builder
	fmt.Fprintf(&b, `<div class=bw-scroll><svg viewBox="0 0 %d %d" role=img aria-label="%s">`, w, h, title)
	for v := 0; v <= ceil; v += step {
		fmt.Fprintf(&b, `<line class=grid x1="%d" x2="%d" y1="%.1f" y2="%.1f"/><text class=axis x="%d" y="%.1f" text-anchor="end">%s</text>`, left, w, y(v), y(v), left-9, y(v)+4, shortNum(v))
	}
	for i, r := range rows {
		x, wide := float64(left)+float64(i)*slot+slot*0.16, slot*0.68
		total := r.total()
		fmt.Fprintf(&b, `<g class=col tabindex=0 data-when="%s%s" data-b="%s" data-g="%s" data-e="%s" data-a="%s" data-t="%s"><rect class=hit x="%.1f" y="%d" width="%.1f" height="%d"/>`,
			r.label, unit, commas(r.blocked), commas(r.grass), commas(r.other), commas(r.answered), commas(total), float64(left)+float64(i)*slot, top, slot, h-bottom-top)
		base, last := 0, -1
		parts := [4]int{r.blocked, r.grass, r.other, r.answered}
		for k, v := range parts {
			if v > 0 {
				last = k
			}
		}
		for k, v := range parts {
			if v == 0 {
				continue
			}
			lo, hi := y(base), y(base+v)
			tall := max(lo-hi-1.5, 1)
			if k == last && tall > 4 { // only the end of the column is rounded
				fmt.Fprintf(&b, `<path fill="%s" d="M%.1f %.1fv-%.1fq0-4 4-4h%.1fq4 0 4 4v%.1fz"/>`, chartVars[k], x, lo, tall-4, wide-8, tall-4)
			} else {
				fmt.Fprintf(&b, `<rect fill="%s" x="%.1f" y="%.1f" width="%.1f" height="%.1f"/>`, chartVars[k], x, lo-tall, wide, tall)
			}
			base += v
		}
		if total*5 > most { // numbers only on the big columns
			fmt.Fprintf(&b, `<text class=num x="%.1f" y="%.1f" text-anchor="middle">%s</text>`, x+wide/2, y(total)-7, shortNum(total))
		}
		fmt.Fprintf(&b, `<text class=axis x="%.1f" y="%d" text-anchor="middle">%s</text></g>`, x+wide/2, h-bottom+19, r.label)
	}
	for i, m := range marks {
		x := float64(left) + (float64(m.column)+m.into)*slot
		ty := 16 + i*18
		fmt.Fprintf(&b, `<line class=mark x1="%.1f" x2="%.1f" y1="%d" y2="%d"/><text class=note x="%.1f" y="%d" text-anchor="end">%s</text>`, x, x, ty-10, h-bottom, x-7, ty, m.text)
	}
	b.WriteString(`</svg></div>`)
	return b.String()
}

func chartTable(rows []chartRow, first string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<details><summary>Show the numbers</summary><table><tr><th>%s</th><th>Blocked</th><th>Grass</th><th>Puzzle/errors</th><th>Answered</th></tr>`, first)
	for _, r := range rows {
		fmt.Fprintf(&b, `<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`, r.label, commas(r.blocked), commas(r.grass), commas(r.other), commas(r.answered))
	}
	b.WriteString(`</table></details>`)
	return b.String()
}

const chartCSS = `<style>
.bw{--cb:#3987e5;--cg:#1f9d63;--ce:#8b8f99;--ca:#d97706}
.bw-hero{border:1px solid var(--line);border-radius:22px;padding:26px 24px 20px;margin:0 0 12px;background:radial-gradient(120% 160% at 0% 0%,#3987e52e,transparent 55%),radial-gradient(120% 160% at 100% 100%,#1f9d632e,transparent 55%),var(--card)}
.bw-hero small{display:block;color:var(--dim);font-size:13px;text-transform:uppercase;letter-spacing:.09em}.bw-hero strong{display:block;font-size:clamp(46px,11vw,84px);line-height:1.05;letter-spacing:-.04em;font-variant-numeric:tabular-nums;margin:2px 0 14px}
.bw-bar{display:flex;gap:2px;height:12px;border-radius:99px;overflow:hidden}.bw-bar i{display:block;min-width:3px}
.bw-hero p{display:flex;flex-wrap:wrap;gap:4px 18px;margin:12px 0 0;font-size:14px}.bw-hero p i{display:inline-block;width:10px;height:10px;border-radius:3px;margin-right:7px}
.bw-tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin:0 0 22px}
.bw-tiles div,.bw-card{border:1px solid var(--line);border-radius:18px;background:var(--card)}
.bw-tiles div{padding:14px 16px}.bw-tiles b{display:block;font-size:30px;letter-spacing:-.02em;line-height:1.15;font-variant-numeric:tabular-nums}.bw-tiles span{color:var(--dim);font-size:13px;line-height:1.35;display:block}
@media (max-width:600px){.bw-tiles{grid-template-columns:1fr 1fr;gap:8px}.bw-tiles b{font-size:25px}.bw-hero{padding:18px 16px 16px}.bw-card{padding:14px 12px 8px}.bw table{font-size:12.5px}.bw th,.bw td{padding-left:10px}}
.bw-asked{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:6px 28px}.bw-asked h3{margin:4px 0 8px;font-size:15px}.bw-asked ul{list-style:none;margin:0 0 8px;padding:0}.bw-asked li{display:grid;grid-template-columns:minmax(0,1.4fr) 1fr auto;gap:10px;align-items:center;padding:3px 0;font-size:14px}.bw-asked span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.bw-asked i{display:block;height:8px}.bw-asked em{display:block;height:100%;background:var(--cb);border-radius:0 4px 4px 0}.bw-asked b{font-variant-numeric:tabular-nums;font-weight:600}
.bw-card{padding:18px 18px 12px;margin:0 0 18px}.bw-card h2{margin:0 0 2px;font-size:19px}.bw-card p{margin:0 0 12px;color:var(--dim);font-size:14px}
.bw-key{display:flex;flex-wrap:wrap;gap:6px 18px;font-size:13.5px;margin:0 0 6px}.bw-key i{display:inline-block;width:11px;height:11px;border-radius:3px;margin-right:7px}
.bw-scroll{overflow-x:auto}.bw svg{display:block;width:100%;min-width:640px;height:auto;font:12px system-ui,sans-serif}
.bw .grid{stroke:currentColor;opacity:.11}.bw .axis{fill:currentColor;opacity:.6}.bw .num{fill:currentColor;font-weight:600}
.bw .mark{stroke:currentColor;opacity:.55;stroke-dasharray:3 4}.bw .note{fill:currentColor;font-size:12px}
.bw .hit{fill:transparent}.bw .col:hover .hit,.bw .col:focus .hit{fill:currentColor;fill-opacity:.07}.bw .col{outline:none}
.bw details{margin:8px 0 4px;font-size:14px}.bw summary{cursor:pointer;color:var(--dim)}.bw table{border-collapse:collapse;margin-top:8px;font-variant-numeric:tabular-nums}.bw th,.bw td{text-align:right;padding:3px 0 3px 22px}.bw th:first-child,.bw td:first-child{text-align:left;padding-left:0}
#bw-tip{position:fixed;z-index:50;pointer-events:none;background:#14161c;color:#f2f2f2;border:1px solid #fff3;border-radius:10px;padding:9px 12px;font-size:13px;line-height:1.7;box-shadow:0 8px 30px #0007;white-space:nowrap}#bw-tip i{display:inline-block;width:9px;height:9px;border-radius:2px;margin-right:7px}
</style>`

const chartJS = `<div id=bw-tip hidden></div><script>(function(){const t=document.getElementById('bw-tip'),c=['#3987e5','#1f9d63','#8b8f99','#d97706'],n=['Blocked','Grass','Puzzle/errors','Answered'],k=['b','g','e','a'];
function show(g,x,y){t.textContent='';const h=document.createElement('b');h.textContent=g.dataset.when+' · '+g.dataset.t+' searches';t.append(h);
k.forEach((key,i)=>{const d=document.createElement('div'),s=document.createElement('i');s.style.background=c[i];d.append(s,n[i]+': '+g.dataset[key]);t.append(d)});
t.hidden=false;t.style.left=Math.max(8,Math.min(x+14,innerWidth-t.offsetWidth-8))+'px';t.style.top=Math.max(8,y-t.offsetHeight-12)+'px'}
document.querySelectorAll('.bw .col').forEach(g=>{g.addEventListener('pointermove',e=>show(g,e.clientX,e.clientY));g.addEventListener('pointerleave',()=>t.hidden=true);
g.addEventListener('focus',()=>{if(!g.matches(':focus-visible'))return;const r=g.getBoundingClientRect();show(g,r.left,r.top+80)});g.addEventListener('blur',()=>t.hidden=true)});addEventListener('scroll',()=>t.hidden=true,{passive:true});
document.querySelectorAll('.bw-scroll').forEach(s=>s.scrollLeft=s.scrollWidth)})();</script>`

func chartPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=60")
	data, hours, days, marks, ok := chartRead()
	if !ok {
		fmt.Fprint(w, featPage("Bot wave chart", `<h1>The bot wave</h1><p class=lead>The numbers are not there at the moment. Try again in a few minutes.</p>`))
		return
	}
	blocked, all, peak, peakAt := 0, 0, 0, ""
	for _, h := range hours {
		total := h.total()
		blocked += h.blocked + h.grass
		all += total
		if total > peak {
			peak, peakAt = total, h.label
		}
	}
	full := hours[max(len(hours)-2, 0)] // the last hour that is over
	minutes := max(int(time.Since(time.Unix(data.Updated, 0)).Minutes()), 0)
	age := fmt.Sprintf("updated %d minutes ago", minutes)
	if minutes == 1 {
		age = "updated 1 minute ago"
	} else if minutes == 0 {
		age = "updated just now"
	}
	key := `<div class=bw-key>`
	for i, name := range chartNames {
		key += fmt.Sprintf(`<span><i style="background:%s"></i>%s</span>`, chartVars[i], name)
	}
	key += `</div>`
	tile := func(big, small string) string { return `<div><b>` + big + `</b><span>` + small + `</span></div>` }
	_, grassFollowed := grassTotals()
	grassShown := 0 // from Cloudflare's numbers: it keeps the grass page itself, so this server no longer sees each visit
	for _, v := range data.Days {
		grassShown += v.G
	}
	// the answered searches alone, on their own scale: beside a wave they are too small to see
	only := make([]chartRow, len(hours))
	for i, h := range hours {
		only[i] = chartRow{label: h.label, answered: h.answered}
	}
	hero := ""
	if len(days) > 0 { // the newest day, which Cloudflare counts in UTC
		d := days[len(days)-1]
		parts := [4]int{d.blocked, d.grass, d.other, d.answered}
		bar, list := "", ""
		for i, v := range parts {
			if v > 0 {
				bar += fmt.Sprintf(`<i style="flex:%d;background:%s"></i>`, v, chartVars[i])
			}
			list += fmt.Sprintf(`<span><i style="background:%s"></i>%s <b>%s</b></span>`, chartVars[i], chartNames[i], commas(v))
		}
		hero = `<div class=bw-hero><small>Searches stopped on ` + d.label + ` (UTC)</small><strong>` + commas(d.blocked+d.grass) + `</strong><div class=bw-bar aria-hidden=true>` + bar + `</div><p>` + list + `</p></div>`
	}
	why := `<div class=bw-card><h2>Why?</h2>` +
		`<p><b>Why do bots search here?</b> We do not know for sure; they have not told us. A likely reason is that someone collects search results in bulk, with many addresses, so that no single one stands out.</p>` +
		`<p><b>Why block them?</b> A flood of searches keeps the server busy and people wait. On 3 December searches hung for hours.</p>` +
		`<p><b>Why touch grass?</b> Searches from the two networks that sent the most get a page that suggests going outside, instead of results.</p>` +
		`<p><b>Why caching?</b> A copy that is already there costs our server nothing. Cloudflare keeps the grass page for a month and many ordinary pages for up to a minute, and our server keeps the matches of a search in memory for about 5 minutes. These numbers are fetched every 5 minutes, so the chart is a little behind.</p>` +
		`<p><b>I am a person and was blocked. Why?</b> Your address or network looked like the bots. Sorry. Programs that behave are welcome: take a <a href="/developers#keys">free API key</a> or the <a href=/data>daily data dump</a>.</p></div>`
	asked := ""
	if wh := data.What; wh != nil && wh.Total > 0 {
		list := func(title string, rows []chartWord, keep func(string) bool) string {
			out, most := "", 0
			for _, x := range rows {
				if !keep(x.W) {
					continue
				}
				most = max(most, x.N)
				out += fmt.Sprintf(`<li><span>%s</span><i><em style="width:%d%%"></em></i><b>%s</b></li>`, html.EscapeString(x.W), max(100*x.N/most, 2), commas(x.N))
			}
			if out == "" {
				return ""
			}
			return `<div><h3>` + title + `</h3><ul>` + out + `</ul></div>`
		}
		asked = fmt.Sprintf(`<div class=bw-card><h2>What bots search most</h2><p>From the latest %s refused searches. %d%% of them asked for one website (site:). The numbers are different addresses that used the word or site.</p><div class=bw-asked>`, commas(wh.Total), 100*wh.Site/wh.Total) +
			list("Words", wh.Words, func(s string) bool { return !adultQuery(s) }) + list("Websites", wh.Sites, func(s string) bool { return !adultHost(s) }) + `</div></div>`
	}
	board := ""
	if len(data.Good) > 0 {
		about := map[string]string{
			"Googlebot": "Google. Still asks for ads.txt.", "bingbot": "Bing. Reads the rules twice.", "Applebot": "Apple. Quick visits, good taste.",
			"meta-webindexer": "Meta. Dresses as a browser, signs its name.", "Amzn-SearchBot": "Amazon. Likes the Minecraft page.", "Amazonbot": "Amazon.",
			"YandexBot": "Yandex. In and out in seconds.", "Bravebot": "Brave Search.", "DuckDuckBot": "DuckDuckGo. Quack.", "SemrushBot": "Semrush, SEO.",
			"AhrefsBot": "Ahrefs, SEO.", "DotBot": "Moz, SEO.", "OAI-SearchBot": "OpenAI search.", "Google-InspectionTool": "Google, when somebody presses a test button.",
			"Discordbot": "Somebody shared a link.", "facebookexternalhit": "Somebody shared a link.", "Baiduspider": "Baidu.", "Googlebot-Image": "Google pictures.",
		}
		medal := []string{"&#129351;", "&#129352;", "&#129353;"}
		most := max(data.Good[0].N, 1)
		rows := ""
		for i, x := range data.Good {
			place := strconv.Itoa(i + 1)
			if i < len(medal) {
				place = medal[i]
			}
			rows += fmt.Sprintf(`<li style="display:grid;grid-template-columns:34px 1fr auto;gap:2px 10px;align-items:center;padding:9px 0;border-bottom:1px solid var(--line)"><span>%s</span><span><b>%s</b> <small style="color:var(--dim)">%s</small></span><b>%s</b><i style="grid-column:2/4;height:5px;border-radius:9px;background:var(--acc);width:%d%%"></i></li>`,
				place, html.EscapeString(x.W), html.EscapeString(about[x.W]), commas(x.N), max(100*x.N/most, 1))
		}
		board = `<div class=bw-card id=good><h2>&#127942; Good bot leaderboard</h2><p>Who crawled the most in the last 24 hours. Only bots that Cloudflare has verified. New numbers every 5 minutes.</p><ol style="list-style:none;margin:0;padding:0">` + rows + `</ol></div>`
	}
	body := chartCSS + `<div class=bw><h1>The bot wave</h1><p class=lead>A bot network sends masses of searches to Flowsearch. This is what arrives, and what happens to it. <b>Live</b>, ` + age + `.</p>` + why + board + hero + `<div class=bw-tiles>` +
		tile(shortNum(all), "searches in the last 23 hours") +
		tile(fmt.Sprintf("%d%%", 100*blocked/max(all, 1)), "of them blocked or stopped at the check") +
		tile(shortNum(peak), "searches in the busiest hour ("+peakAt+":00)") +
		tile(shortNum(full.answered), "searches answered in the hour from "+full.label+":00") +
		tile("&#127793; "+shortNum(grassShown), "bot searches sent to touch grass") +
		tile("&#127807; "+shortNum(grassFollowed), "times someone went on to the grass") +
		`</div><div class=bw-card><h2>The last 23 hours</h2><p>German time. The last column is the hour that is still running.</p>` + key +
		chartSVG(hours, "Searches per hour, split into blocked, errors and answered", ":00", niceStep(hours), marks) + chartTable(hours, "Hour from") +
		`</div>` + asked + `<div class=bw-card><h2>Searches that got results</h2><p>Only the answered ones, per hour, on their own scale.</p>` +
		chartSVG(only, "Answered searches per hour", ":00", niceStep(only), nil) +
		`</div><div class=bw-card><h2>Day by day</h2><p>Days as Cloudflare counts them (UTC). Today is not over yet.</p>` + key +
		chartSVG(days, "Searches per day", "", niceStep(days), nil) + chartTable(days, "Day") +
		`</div><p style="color:var(--dim);font-size:13px">Search pages and search API. Source: Cloudflare analytics of flowsearch.org, fetched every 5 minutes; sampled, so close and not exact. "Blocked" is every refusal with status 403, which includes checks that were not passed; "Sent to touch grass" is every search redirected to the grass page (302); "Puzzle shown, errors" is every other answer of 400 and above, which includes our own computing puzzle (status 429).</p></div>` + chartJS +
		`<script>setTimeout(function(){if(!document.hidden)location.reload()},300000);document.addEventListener('visibilitychange',function(){if(!document.hidden&&Date.now()-performance.timeOrigin>300000)location.reload()})</script>`
	fmt.Fprint(w, featPage("Bot wave chart", body))
}

func init() { http.HandleFunc("/chart", chartPage) }
