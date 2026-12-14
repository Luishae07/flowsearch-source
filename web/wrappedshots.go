package main

// /screenshots/wrapped: the screenshot collection as story slides (the look of wrapped.go). JPEG XL pictures only.

import (
	"fmt"
	"html"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// topCounts: the five biggest of a tally, as chart lines
func topCounts(tally map[string]int) (names []string, values []int) {
	keys := make([]string, 0, len(tally))
	for k := range tally {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if tally[a] != tally[b] {
			return tally[b] - tally[a]
		}
		return strings.Compare(a, b)
	})
	for _, k := range keys[:min(5, len(keys))] {
		names = append(names, `<span>`+html.EscapeString(k)+` · `+commas(tally[k])+`</span>`)
		values = append(values, tally[k])
	}
	return names, values
}

func wrappedShots(w http.ResponseWriter, r *http.Request) {
	all := shotList() // newest first, adult sites already left out
	if len(all) == 0 {
		http.Redirect(w, r, "/screenshots", http.StatusFound)
		return
	}
	img := func(e shotEntry) string {
		return `<img src="` + html.EscapeString(shotImg(e)) + `" alt="" loading=lazy>`
	}
	some := func(n int) (out []string) {
		for _, i := range rand.Perm(len(all))[:min(n, len(all))] {
			out = append(out, img(all[i]))
		}
		return out
	}
	photo := func(e shotEntry) string {
		return `<div style="width:100%">` + img(e) + `</div><p style="font-size:17px;overflow-wrap:anywhere">` + html.EscapeString(clip(e.Host, 60)) + ` · ` + shotAgo(e.At) + `</p>`
	}

	fronts, single, today, week, clean, graded := 0, 0, 0, 0, 0, 0
	days, hours, perSite, endings := map[string]int{}, [24]int{}, map[string]int{}, map[string]int{}
	var longest, shortest shotEntry
	var monks []shotEntry
	for _, e := range all {
		host := strings.TrimPrefix(hostOf(shotOpen(e)), "www.")
		if e.Key != "" {
			single++
			perSite[host]++
		} else {
			fronts++
			if i := strings.LastIndexByte(host, '.'); i >= 0 {
				endings[host[i:]]++
			}
			if len(host) > len(longest.Host) {
				longest = e
			}
			if shortest.Host == "" || len(host) < len(shortest.Host) {
				shortest = e
			}
			if n := shotScore(e); n > 0 {
				graded++
				if n == 10 {
					clean++
					monks = append(monks, e)
				}
			}
		}
		if age := time.Since(e.At); age < 24*time.Hour {
			today++
			week++
		} else if age < 7*24*time.Hour {
			week++
		}
		days[e.At.Format("Monday 2 January")]++
		hours[e.At.Hour()]++
	}
	bestDay, bestHour := "", 0
	for d, n := range days {
		if n > days[bestDay] {
			bestDay = d
		}
	}
	for h, n := range hours {
		if n > hours[bestHour] {
			bestHour = h
		}
	}

	// the size of the files, and what the oldest picture and the sites with the most trackers are
	var bytes int64
	var snitches []shotEntry
	letters, weekdays := map[string]int{}, map[string]int{}
	german := 0
	for _, e := range all {
		path := ""
		if e.Key != "" {
			path = pageShotFile(e.Key)
		} else {
			path = shotFile(e.Host)
			host := strings.TrimPrefix(e.Host, "www.")
			if host != "" {
				letters[strings.ToUpper(host[:1])]++
			}
			if strings.HasSuffix(host, ".de") {
				german++
			}
			if n := shotScore(e); n > 0 && n <= 3 {
				snitches = append(snitches, e)
			}
		}
		if info, err := os.Stat(path); err == nil {
			bytes += info.Size()
		}
		weekdays[e.At.Weekday().String()]++
	}
	// columns: pictures on each of the last 14 days, as upright bars
	var columns strings.Builder
	var daily [14]int
	most := 1
	for _, e := range all {
		if d := int(time.Since(e.At).Hours() / 24); d >= 0 && d < 14 {
			daily[13-d]++
			most = max(most, daily[13-d])
		}
	}
	columns.WriteString(`<div style="display:flex;align-items:flex-end;gap:6px;height:220px;width:100%">`)
	for _, n := range daily {
		fmt.Fprintf(&columns, `<i title="%d" style="flex:1;border-radius:6px 6px 0 0;background:var(--ink);height:%d%%"></i>`, n, max(2, n*100/most))
	}
	columns.WriteString(`</div>`)
	pick := func(list []shotEntry, n int) (out []string) {
		for _, i := range rand.Perm(len(list))[:min(n, len(list))] {
			out = append(out, img(list[i]))
		}
		return out
	}
	grid := func(pictures []string) string { // a contact sheet
		return `<div style="display:grid;grid-template-columns:repeat(3,1fr);gap:8px;width:100%">` + strings.Join(pictures, "") + `</div>`
	}
	// guess the website: one front page and three names
	guess := func() string {
		var fronts []shotEntry
		for _, e := range all {
			if e.Key == "" {
				fronts = append(fronts, e)
			}
		}
		if len(fronts) < 3 {
			return ""
		}
		p := rand.Perm(len(fronts))[:3]
		right := fronts[p[0]]
		var buttons []string
		for n, i := range p {
			mark := ""
			if n == 0 {
				mark = " data-right"
			}
			buttons = append(buttons, `<button type=button`+mark+`>`+html.EscapeString(clip(fronts[i].Host, 28))+`</button>`)
		}
		rand.Shuffle(len(buttons), func(i, j int) { buttons[i], buttons[j] = buttons[j], buttons[i] })
		return `<p data-stay>Whose front page is this?</p><div style="width:72%">` + img(right) + `</div><div class=quiz>` + strings.Join(buttons, "") + `</div><p id=verdict>Take a guess</p>`
	}

	var b strings.Builder
	b.WriteString(strings.Replace(wrappedHead, "<title>Your Flowsearch Wrapped</title>", "<title>Screenshot Wrapped 2026</title>", 1))
	b.WriteString(wallCSS + `<div id=st><canvas id=sky></canvas><div id=bars></div><a id=x href="/screenshots">✕</a>` +
		`<div id=w role=alertdialog aria-labelledby=wt><h1 id=wt>⚠️ Seizure warning</h1><p>This show has changing colours and animations. People with photosensitive epilepsy may prefer calm mode.</p>` +
		`<button type=button id=go>Start the show</button><button type=button id=calm>Calm mode (no animations)</button></div>`)
	slide := func(icon, inner string) {
		fmt.Fprintf(&b, `<section class=s style="--pop:#7c5cff"><span class=ic aria-hidden=true>%s</span>%s</section>`, icon, inner)
	}
	count := func(n int) string { return `<b class=long data-n="` + fmt.Sprint(n) + `">0</b>` }

	slide("📸", wall(some(15), "back")+`<p>The year in pictures.</p><b class=long>Screenshot Wrapped</b><p>Tap to begin</p>`)
	chapter := func(n, title, line string) {
		slide("🎬", `<p class=chap>Chapter `+n+`</p><b class=long>`+title+`</b><p>`+line+`</p>`)
	}
	chapter("one", "The Camera", "A robot, a dark mode, and a lot of clicking.")
	slide("🤔", `<p data-stay>Guess first: how many pictures hang on the Wall?</p><div class=quiz><button type=button>`+commas(len(all)/7+3)+`</button><button type=button data-right>`+commas(len(all))+
		`</button><button type=button>`+commas(len(all)*5+11)+`</button></div><p id=verdict>Take a guess</p>`)
	slide("🖼️", wall(some(18), "")+`<div class=sign><p>Our robot has taken and kept</p>`+count(len(all))+`<p>pictures of the web.</p></div>`)
	slide("☀️", `<p>In the last 24 hours alone</p>`+count(today)+`<p>new ones. This week: `+commas(week)+`.</p>`)
	slide("📈", `<p>The last 14 days, day by day</p>`+columns.String()+`<p>Today is on the right.</p>`)
	slide("📅", `<p>The busiest day was</p><b class=long>`+bestDay+`</b><p>`+commas(days[bestDay])+` pictures from that day are on the Wall.</p>`)
	slide("⏰", `<p>The robot's favourite hour</p><b>`+fmt.Sprintf("%02d:00", bestHour)+`</b><p>(server time). `+commas(hours[bestHour])+` pictures taken in it.</p>`)
	if names, values := topCounts(weekdays); len(names) > 0 {
		slide("🗓️", `<p>The robot's hardest working days of the week</p>`+chart(names, values))
	}
	chapter("two", "The Album", "Heavy, if you printed it.")
	slide("💾", `<p>All pictures together weigh</p><b class=long>`+fmt.Sprintf("%.1f MB", float64(bytes)/1e6)+`</b><p>About `+fmt.Sprintf("%d KB", bytes/int64(len(all))/1000)+` each. Thank you, JPEG XL.</p>`)
	slide("🍿", `<p>As a slideshow, 4 seconds a picture, you would sit for</p><b class=long>`+fmt.Sprintf("%.1f hours", float64(len(all))*4/3600)+`</b><p>Bring snacks.</p>`)
	// a postcard is about a third of a millimetre thick
	slide("🗼", `<p>Printed as postcards and stacked, the pile would be</p><b class=long>`+fmt.Sprintf("%.1f m", float64(len(all))*0.00033)+`</b><p>high. Do not stand next to it.</p>`)
	slide("🎞️", `<p>A random page of the album</p>`+grid(some(12)))
	slide("🚪", `<p>Of every 100 pictures,</p>`+waffle(fronts, len(all))+`<p>`+fmt.Sprint((fronts*100+len(all)/2)/len(all))+` are front doors. The rest are single pages.</p>`)
	chapter("three", "The Models", "Who sat for us.")
	if g := guess(); g != "" {
		slide("🕵️", g)
	}
	if names, values := topCounts(perSite); len(names) > 0 {
		slide("🏆", `<p>Most photographed: single pages per website</p>`+chart(names, values))
	}
	if names, values := topCounts(endings); len(names) > 0 {
		slide("🌍", `<p>Favourite address endings</p>`+chart(names, values))
	}
	if names, values := topCounts(letters); len(names) > 0 {
		slide("🔤", `<p>Website names love to start with</p>`+chart(names, values))
	}
	if german > 0 {
		slide("🥨", `<p>German front pages (.de), photographed</p>`+count(german)+`<p>Ordnung muss sein.</p>`)
	}
	if g := guess(); g != "" {
		slide("🧠", g)
	}
	if longest.Host != "" {
		slide("🐍", `<p>The longest name that sat for a portrait</p>`+photo(longest))
		slide("🐜", `<p>And the shortest</p>`+photo(shortest))
	}
	if len(monks) > 0 {
		chapter("four", "The Pig", "Pretty faces, secret habits.")
		m := pick(monks, 15)
		slide("🐽", `<p>The pig sniffed `+commas(graded)+` of these websites.</p>`+count(clean)+`<p>had no trackers at all.</p>`)
		slide("🧘", wall(m, "")+`<div class=sign><p>The monks, in their best robes.</p></div>`)
	}
	if len(snitches) > 0 {
		slide("🚨", `<p>And then there are the ones with a privacy score of 3 or less:</p>`+count(len(snitches))+`<p>They look so innocent.</p>`)
		slide("📷", `<p>Their mugshots</p>`+grid(pick(snitches, 9)))
	}
	chapter("finale", "The Gallery", "Last round.")
	slide("🏛️", `<p>The oldest picture still hanging</p>`+photo(all[len(all)-1]))
	slide("🎲", `<p>Picture of the day</p>`+photo(all[rand.IntN(len(all))]))
	slide("🆕", `<p>Hot off the camera</p>`+photo(all[0]))
	slide("🦁", `<p>That was the Wall.</p><div class=card><div><small>Pictures</small><strong>`+commas(len(all))+`</strong></div><div><small>This week</small><strong>`+commas(week)+
		`</strong></div><div class=wide><small>Dress code</small><strong>Dark mode</strong></div></div><button type=button id=share data-n2="`+commas(len(all))+`">Share picture</button><a href="/screenshots">See the Wall</a>`)
	b.WriteString(`</div>` + wrappedScript + `<script>
const sb=document.getElementById('share');if(sb)sb.onclick=()=>{const c=document.createElement('canvas');c.width=1080;c.height=1920;const x=c.getContext('2d');x.fillStyle='#2e1a9e';x.fillRect(0,0,1080,1920);
[...document.querySelectorAll('.s img')].filter(i=>i.complete&&i.naturalWidth).slice(0,8).forEach((i,k)=>{const h=i.naturalWidth*.625;x.drawImage(i,0,0,i.naturalWidth,Math.min(h,i.naturalHeight),40+(k%2)*510,40+Math.floor(k/2)*320,490,306)});
x.fillStyle='#cdf564';x.textAlign='center';const t=(s,y,px)=>{x.font='900 '+px+'px system-ui,sans-serif';x.fillText(s,540,y,980)};t('SCREENSHOT',1430,120);t('WRAPPED 2026',1530,90);t(sb.dataset.n2+' pictures',1700,100);t('flowsearch.org/screenshots/wrapped',1860,42);
const a=document.createElement('a');a.href=c.toDataURL('image/png');a.download='screenshot-wrapped-2026.png';a.click()};
</script>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	fmt.Fprint(w, b.String())
}

func init() { http.HandleFunc("/screenshots/wrapped", wrappedShots) }
