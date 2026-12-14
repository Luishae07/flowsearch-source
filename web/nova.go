package main

// NOVA: a new interface for Flowsearch, written from scratch (markup in this file, styles in novacss.go, scripts in novajs.go).
//   * novaHome    the home page: a header, a hero with a search box and mode chips, quick tiles, a forums spotlight, live numbers, footer links
//   * novaHeader  the header of every inner page (logo, search box, menu, theme button, command palette button)
//   * novaWrap    the frame of an inner page (header, main, footer strip, scripts)
// The search results keep their classes r / t / site / s / meta (other scripts look for them) and get the nv-* classes on top.

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
)

// novaLogo: a small coloured mark and the name in two weights.
func novaLogo() string {
	return `<a class=nv-logo href=/ aria-label="Flowsearch home"><svg viewBox="0 0 32 32" width=30 height=30 aria-hidden=true>` +
		`<circle cx=16 cy=16 r=15 fill="#4f46e5"/><circle cx=14 cy=14 r=6.2 fill=none stroke="#fff" stroke-width=2.6 />` +
		`<path d="M19 19l6 6" stroke="#fff" stroke-width=3 stroke-linecap=round /></svg>` +
		`<span><b>Flow</b>search</span></a>`
}

// novaSearch: the search form. mode is the tab ("" = web, forums, videos, shopping); the hidden field keeps it when the form is sent.
func novaSearch(q, placeholder, mode string, focus bool, big bool) string {
	af := ""
	if focus {
		af = " autofocus"
	}
	cls := "sbox nv-sbox"
	if big {
		cls += " nv-big"
	}
	tab := ""
	if mode != "" {
		tab = `<input type=hidden name=tab value="` + html.EscapeString(mode) + `">`
	}
	return fmt.Sprintf(`<form class="%s" action=/search role=search>%s<span class=nv-sico aria-hidden=true>⌕</span><input name=q value="%s" aria-label=Search placeholder="%s" autocomplete=off spellcheck=false%s><button type=submit>Search</button></form>`,
		cls, tab, html.EscapeString(q), html.EscapeString(placeholder), af)
}

// novaNav: the links of the header (the same on every page).
func novaNav(de bool) string {
	tr := func(en, g string) string {
		if de {
			return g
		}
		return en
	}
	var b strings.Builder
	b.WriteString(`<nav class=nv-nav aria-label="Main">`)
	b.WriteString(`<a href="/forum">Flowforum</a>`)
	b.WriteString(`<a href="/ask">` + tr("Forums", "Foren") + `</a>`)
	b.WriteString(`<a href="/screenshots">Screenshots</a>`)
	b.WriteString(`<a href="/live">Live</a>`)
	b.WriteString(`<a href="/developers">API</a>`)
	b.WriteString(`<details class=nv-more><summary>` + tr("More", "Mehr") + `</summary><div>`)
	for _, l := range [][2]string{{"/compare", tr("Compare", "Vergleichen")}, {"/tools", tr("Tools", "Werkzeuge")}, {"/quiz", tr("Guess the website", "Rate die Website")}, {"/data", tr("Data dumps", "Datendumps")}, {"/communities", tr("Find communities", "Communities finden")}, {"/rules", tr("Block / boost sites", "Websites sperren / bevorzugen")},{"/crawling", tr("Help crawl", "Beim Crawlen helfen")}, {"/opencrawling", tr("Add your site", "Website hinzufügen")},{"/webmaster", tr("Site owners", "Webmaster")},{"/about", tr("About", "Über uns")}, {"/settings", tr("Settings", "Einstellungen")}} {
		b.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, l[0], html.EscapeString(l[1])))
	}
	b.WriteString(`</div></details></nav>`)
	return b.String()
}

// novaTools: the two small buttons at the right of the header: the command palette (Ctrl+K) and the theme.
func novaTools() string {
	return `<div class=nv-tools><button type=button class=nv-ibtn id=nvpal title="Quick menu (Ctrl+K)" aria-label="Quick menu">⌘K</button>` +
		`<button type=button class=nv-ibtn id=nvtheme title="Light / dark" aria-label="Switch light and dark">◐</button></div>`
}

// novaHeader: the sticky header of inner pages.
func novaHeader(q string, de bool) string {
	ph := "Search Flowsearch"
	if de {
		ph = "Flowsearch durchsuchen"
	}
	return `<header class=nv-head><div class=nv-bar>` + novaLogo() + novaSearch(q, ph, "", q == "", false) + novaNav(de) + novaTools() + `</div></header>`
}

// novaFooter: the same columns as everywhere, in the new style.
func novaFooter() string {
	return `<footer class=nv-foot><div class=nv-fcols>` +
		`<div><b>Flowsearch</b><span>An independent, open source search engine.</span><a href=/about>About</a><a href=/news>News</a><a href=/status>Status</a></div>` +
		`<div><b>Explore</b><a href=/forum>Flowforum</a><a href=/screenshots>Screenshots</a><a href=/live>Live stats</a><a href=/compare>Compare</a><a href=/tools>Tools</a></div>` +
		`<div><b>Build with it</b><a href=/developers>API</a><a href=/data>Data dumps</a><a href=https://mcp.flowsearch.org>MCP server</a><a href=https://github.com/Luishae07/flowsearch-source>Source code</a><a href=/account>API keys</a></div>` +
		`<div><b>Site owners</b><a href=/rules>Block / boost sites</a><a href=/opencrawling>Add your site</a><a href=/webmaster>Webmaster tools</a><a href=/webmaster/remove>Remove personal info</a></div>` +
		`<div><b>Legal</b><a href=/privacy>Privacy</a><a href=/terms>Terms</a><a href=/impressum.txt>Impressum</a><a href=/settings>Settings</a><a href="/de?set=1" rel=nofollow>Deutsch</a></div>` +
		`</div><p class=nv-fbase>Open source under the AGPL-3.0 · ` + humanN(visitsNow()) + ` visits</p></footer>` + termsGateJS
}

// novaPalette: the quick menu (Ctrl+K): a box that filters a list of places and actions.
func novaPalette() string {
	items := [][2]string{
		{"/", "Home"}, {"/forum", "Flowforum: our own forum"}, {"/ask", "Forums: ask real people"}, {"/screenshots", "Screenshots"}, {"/live", "Live statistics"},
		{"/compare", "Compare two websites"}, {"/tools", "Tools"}, {"/quiz", "Guess the website"},
		{"/surprise?pick=page", "Surprise me: a random page"}, {"/surprise?pick=forums", "Surprise me: a forum discussion"}, {"/surprise?pick=youtube", "Surprise me: a YouTube video"},
		{"/surprise?pick=music", "Surprise me: random music"}, {"/developers", "API for developers"}, {"/data", "Data dumps"},
		{"/webmaster", "Webmaster tools"}, {"/settings", "Settings"}, {"/privacy", "Privacy"}, {"/terms", "Terms"}, {"/about", "About Flowsearch"},
	}
	var b strings.Builder
	b.WriteString(`<div class=nv-pal id=nvpalbox role=dialog aria-modal=true aria-label="Quick menu" hidden><div class=nv-palin>` +
		`<input id=nvpalq placeholder="Go to a page, or press Enter to search…" autocomplete=off spellcheck=false aria-label="Quick menu">` +
		`<ul id=nvpallist>`)
	for _, it := range items {
		b.WriteString(fmt.Sprintf(`<li><a href="%s">%s</a></li>`, it[0], html.EscapeString(it[1])))
	}
	b.WriteString(`</ul><p>↑ ↓ to move · Enter to open · Esc to close</p></div></div>`)
	return b.String()
}

// novaHelp: the list of keys (press ?), a progress bar for the scroll position, and the place where small messages ("Copied") show.
func novaHelp() string {
	return `<div class=nv-prog id=nvprog></div><div class=nv-toast id=nvtoast role=status aria-live=polite></div>` +
		`<div class=nv-pal id=nvhelp hidden role=dialog aria-modal=true aria-label="Keys"><div class=nv-palin><h3>Keys</h3><dl>` +
		`<dt><kbd>/</kbd></dt><dd>Search</dd><dt><kbd>Ctrl</kbd> <kbd>K</kbd></dt><dd>Quick menu</dd><dt><kbd>j</kbd> <kbd>k</kbd></dt><dd>Next / previous result</dd>` +
		`<dt><kbd>g</kbd></dt><dd>List or grid</dd><dt><kbd>t</kbd></dt><dd>Light / dark</dd><dt><kbd>?</kbd></dt><dd>This list</dd><dt><kbd>Esc</kbd></dt><dd>Close</dd></dl></div></div>`
}

// novaWrap: the frame of an inner page.
func novaWrap(q, body string, de bool) string {
	return `<div class=nv-app>` + novaHeader(q, de) + `<main class="wrap nv-main">` + body + `</main>` + novaFooter() + `</div>` + novaPalette() + novaHelp() + `<button class=nv-top id=nvtop type=button aria-label="Back to top">↑</button>` + novaJS + rulesJS
}

// novaHome: the new home page.
func novaHome(r *http.Request, withDVD bool) string {
	de := isDE(r)
	tr := func(en, g string) string {
		if de {
			return g
		}
		return en
	}
	st := statsJSON()
	pages, sites := st["pages"].(int), st["sites"].(int)
	dvd := ""
	if withDVD {
		dvd = `<div id=dvd class=dvd>OVER ` + pagesBanner(pages) + ` PAGES INDEXED</div>`
	}
	fs := foSummary()
	if fs == nil {
		fs = map[string]int{}
	}
	perMin := fmt.Sprint(st["pages_per_minute"])

	var b strings.Builder
	b.WriteString(dvd + `<div class="nv-app nv-homeapp">`)
	b.WriteString(`<header class="nv-head nv-homehead"><div class=nv-bar>` + novaLogo() + `<span class=nv-sp></span>` + novaNav(de) + novaTools() + `</div></header>`)
	b.WriteString(`<main class=nv-home>`)

	// hero
	b.WriteString(`<section class=nv-hero><p class=nv-greet id=nvgreet></p><p class=nv-eyebrow><i></i>` + tr("Independent · open source · no tracking", "Unabhängig · Open Source · kein Tracking") + `</p>`)
	b.WriteString(`<div class=nv-leo aria-hidden=true>` + leoSVG + `</div>`)
	b.WriteString(`<h1>` + tr("Search the web <em>(and forums)</em>", "Durchsuche das Web <em>(und Foren)</em>") + `</h1>`)
	b.WriteString(`<p class=nv-lead>` + tr("Its own crawler and index, forum discussions, website screenshots and a free API. No ads and no profiles.", "Eigener Crawler und Index, Forendiskussionen, Website-Screenshots und eine freie API. Keine Werbung, keine Profile.") + `</p>`)
	b.WriteString(`<div class=nv-modes id=nvmodes role=tablist aria-label="Search in">` +
		`<button type=button role=tab class=on data-m="">` + tr("Web", "Web") + `</button>` +
		`<button type=button role=tab data-m=forums>` + tr("Forums", "Foren") + `</button>` +
		`<button type=button role=tab data-m=videos>` + tr("Videos", "Videos") + `</button>` +
		`<button type=button role=tab data-m=shopping>` + tr("Shopping", "Shopping") + `</button>` +
		`<button type=button role=tab data-m=stack>Stack Overflow</button>` +
		`<button type=button role=tab data-m=packages>` + tr("Packages", "Pakete") + `</button>` +
		`<button type=button role=tab data-m=webcams>` + tr("Public cameras", "Öffentliche Kameras") + `</button></div>`)
	b.WriteString(novaSearch("", tr("Search the web", "Im Web suchen"), "", true, true))
	b.WriteString(`<div class=nv-recent id=nvrecent></div>`)
	b.WriteString(`<p class=nv-hint>` + tr("Press", "Drücke") + ` <kbd>/</kbd> ` + tr("to search, ", "zum Suchen, ") + `<kbd>Ctrl</kbd> <kbd>K</kbd> ` + tr("for the quick menu", "für das Schnellmenü") + `</p>` + homeTopBlur + dosBox + `<a href="https://mesh.flowsearch.org" style="display:block;max-width:560px;margin:18px auto 0;padding:16px 20px;border:1px solid var(--nv-line);border-radius:18px;background:var(--nv-surface);color:inherit;text-decoration:none;text-align:left"><b style="display:block;font-size:17px">🌍 Flowsearch Mesh →</b><span style="display:block;margin-top:6px;font-size:14.5px;line-height:1.55;color:var(--nv-dim)">` +
		tr("Real 3D photo scans of cities, right in your browser: fly over Berlin, New York, Vienna, Zürich, Hamburg and more, look at houses and streets from any side, take a walk or try the flight simulator. Nothing to install.",
			"Echte 3D-Fotoscans von Städten, direkt im Browser: über Berlin, New York, Wien, Zürich, Hamburg und mehr fliegen, Häuser und Straßen von allen Seiten ansehen, spazieren gehen oder den Flugsimulator ausprobieren. Nichts zu installieren.") +
		`</span></a><a href="https://flight.flowsearch.org" style="display:block;max-width:560px;margin:10px auto 0;padding:16px 20px;border:1px solid var(--nv-line);border-radius:18px;background:var(--nv-surface);color:inherit;text-decoration:none;text-align:left"><b style="display:block;font-size:17px">✈️ Flowsearch Flight →</b><span style="display:block;margin-top:6px;font-size:14.5px;line-height:1.55;color:var(--nv-dim)">` +
		tr("A flight simulator in your browser: fly over the real world and over 3D photo scans, with real weather. Nothing to install.",
			"Ein Flugsimulator im Browser: über die echte Welt und über 3D-Fotoscans fliegen, mit echtem Wetter. Nichts zu installieren.") +
		`</span></a></section>`)

	// numbers
	b.WriteString(fmt.Sprintf(`<section class=nv-nums aria-label="Numbers"><div><b id=nx-pages data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-sites data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-posts data-n="%d" title="%s">%s</b><span>%s</span></div><div><b id=nx-pm data-n="%s">%s</b><span>%s</span></div><div><b id=nx-visits data-n="%d" title="%s">%s</b><span>%s</span></div></section>`,
		pages, commas(pages), humanN(pages), tr("pages", "Seiten"), sites, commas(sites), humanN(sites), tr("websites", "Websites"),
		fs["total"], commas(fs["total"]), humanN(fs["total"]), tr("forum posts", "Forenbeiträge"), html.EscapeString(perMin), html.EscapeString(perMin), tr("pages a minute", "Seiten pro Minute"),
		visitsNow(), commas(visitsNow()), humanN(visitsNow()), tr("visits", "Besuche")))

	// tiles
	b.WriteString(`<section class=nv-tiles>`)
	tile := func(href, ico, title, text string) {
		b.WriteString(fmt.Sprintf(`<a class=nv-tile href="%s"><span class=nv-tico>%s</span><h3>%s</h3><p>%s</p></a>`, href, ico, title, text))
	}
	tile("/ask", "💬", tr("Ask real people", "Echte Menschen fragen"), tr("Answers from forum discussions.", "Antworten aus Forendiskussionen."))
	tile("/screenshots", "🖼️", "Screenshots", tr("Websites as Flowsearch saw them.", "Websites, wie Flowsearch sie sah."))
	tile("/compare", "⚖️", tr("Compare", "Vergleichen"), tr("Two websites side by side.", "Zwei Websites nebeneinander."))
	tile("/tools", "🧮", tr("Tools", "Werkzeuge"), tr("Calculator, units, time in a city.", "Rechner, Einheiten, Uhrzeit in einer Stadt."))
	tile("/developers", "🔌", "API", tr("JSON API, daily dump, MCP server.", "JSON-API, täglicher Dump, MCP-Server."))
	b.WriteString(`</section>`)

	// a strip of website screenshots
	top0, _ := st["top_sites"].([]hostCount)
	var shots strings.Builder
	ns := 0
	for _, h := range top0 {
		host := strings.TrimPrefix(strings.ToLower(h.Host), "www.")
		if ns >= 8 || shotFile(host) == "" || isBlocked(host) || adultHost(host) {
			continue
		}
		shots.WriteString(fmt.Sprintf(`<a href="/site/%s"><img src="/shot/%s.jxl" alt="" loading=lazy onerror="this.parentNode.remove()"><span>%s</span></a>`, url.PathEscape(host), url.PathEscape(host), html.EscapeString(host)))
		ns++
	}
	if ns > 0 {
		b.WriteString(`<section class=nv-strip><div class=nv-sh><h2>` + tr("The web, as Flowsearch saw it", "Das Web, wie Flowsearch es sah") + `</h2><a href=/screenshots>` + tr("All screenshots →", "Alle Screenshots →") + `</a></div><div class=nv-sc>` + shots.String() + `</div></section>`)
	}

	// forums spotlight with fresh posts
	var fp strings.Builder
	shown := 0
	for _, p := range justSaved(8) {
		if shown >= 3 {
			break
		}
		t, _ := p["t"].(string)
		u, _ := p["u"].(string)
		c, _ := p["c"].(string)
		m, _ := p["m"].(int)
		if t == "" || u == "" {
			continue
		}
		fp.WriteString(fmt.Sprintf(`<a class=nv-fpost href="%s" rel="noopener noreferrer"><small>%s · 💬 %d</small><span>%s</span></a>`, html.EscapeString(u), html.EscapeString(c), m, html.EscapeString(t)))
		shown++
	}
	b.WriteString(`<section class=nv-forums><div class=nv-fl><span class=nv-tag>` + tr("FORUMS", "FOREN") + `</span><h2>` + tr("Real answers from <em>real people.</em>", "Echte Antworten von <em>echten Menschen.</em>") + `</h2>` +
		`<p>` + tr("Flowsearch reads open forums, so you find the thread where somebody already solved your problem.", "Flowsearch liest offene Foren, damit du den Thread findest, in dem dein Problem schon gelöst wurde.") + `</p>` +
		`<form class=nv-fform action=/search method=get role=search><input type=hidden name=tab value=forums><input name=q placeholder="` + tr("Search forum posts", "Forenbeiträge durchsuchen") + `" aria-label="Search forum posts" autocomplete=off><button>` + tr("Search forums", "Foren durchsuchen") + `</button></form>` +
		fmt.Sprintf(`<p class=nv-fstats><b>%s</b> %s · <b>%s</b> %s · <b>%s</b> %s</p>`, humanN(fs["total"]), tr("posts", "Beiträge"), humanN(fs["communities"]), tr("communities", "Communities"), humanN(fs["languages"]), tr("languages", "Sprachen")) +
		`</div><div class=nv-fr><h4>` + tr("Just posted", "Gerade gepostet") + `</h4>` + fp.String() + `</div></section>`)

	// surprise me as a dropdown
	b.WriteString(`<section class=nv-sur><div><h2>🎲 ` + tr("Surprise me", "Überrasch mich") + `</h2><p>` + tr("Pick what you want to be surprised with.", "Wähle, womit du überrascht werden willst.") + `</p></div>` +
		`<form action=/surprise method=get id=nvsur><select name=pick id=nvpick aria-label="What to be surprised with">` +
		`<option value=page>` + tr("A random page", "Eine zufällige Seite") + `</option><option value=forums>` + tr("A forum discussion", "Eine Forendiskussion") + `</option><option value=youtube>` + tr("A YouTube video", "Ein YouTube-Video") + `</option><option value=music>` + tr("Random music", "Zufällige Musik") + `</option>` +
		`<option value=amazon>Amazon (amazon.com)</option><option value=products>` + tr("Amazon Germany products", "Amazon-Produkte (DE)") + `</option><option value=minecraft>Minecraft PvP</option><option value=mace>Minecraft mace PvP</option>` +
		`<option value=connector>Claude MCP connector</option><option value=site>` + tr("A site I type…", "Eine Website, die ich eintippe …") + `</option></select>` +
		`<input name=site id=nvsite placeholder="` + tr("A site, like wikipedia.org", "Eine Website, z. B. wikipedia.org") + `" autocomplete=off hidden><button>` + tr("Surprise me", "Überrasch mich") + `</button></form></section>`)

	// popular sites
	if top, _ := st["top_sites"].([]hostCount); len(top) > 0 {
		b.WriteString(`<section class=nv-pop><h4>` + tr("Popular websites", "Beliebte Websites") + `</h4><div>`)
		for i, h := range top {
			if i >= 14 {
				break
			}
			b.WriteString(fmt.Sprintf(`<a href="/search?q=%s">%s<small>%s</small></a>`, url.QueryEscape("site:"+h.Host), html.EscapeString(h.Host), humanN(h.Pages)))
		}
		b.WriteString(`</div></section>`)
	}
	b.WriteString(`</main>` + novaFooter() + `</div>` + novaPalette() + novaHelp() + `<button class=nv-top id=nvtop type=button aria-label="Back to top">↑</button>` + homeLiveJS + novaJS)
	return b.String()
}
