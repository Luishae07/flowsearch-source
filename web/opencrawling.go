package main

// /opencrawling: how a website gets into Flowsearch, for site owners and for anyone who wants a site added. It describes how the crawler and the
// webmaster tools work (sgcrawl, flowcrawl, webmaster.go): the user agent, robots.txt, sitemaps, the limits.

import (
	"fmt"
	"net/http"
)

const openCrawlCSS = `<style>
.oc{max-width:820px;margin:0 auto;padding:6px 4px 60px}
.oc h1{margin:0 0 8px;font-size:clamp(32px,4.6vw,46px);letter-spacing:-.04em}
.oc .lead{opacity:.75;font-size:18px;max-width:38em;margin:0 0 22px}
.oc h2{margin:40px 0 8px;font-size:24px;letter-spacing:-.025em;scroll-margin-top:84px}
.oc h3{margin:22px 0 6px;font-size:13px;letter-spacing:.07em;text-transform:uppercase;opacity:.7}
.oc p,.oc li{line-height:1.65}
.oc ol,.oc ul{padding-left:22px}
.oc code{font:13px ui-monospace,Menlo,monospace;background:rgba(127,127,127,.15);border-radius:5px;padding:1px 6px}
.oc pre{margin:8px 0 14px;padding:14px 16px;border-radius:12px;background:rgba(127,127,127,.12);overflow-x:auto;font:13.5px/1.55 ui-monospace,Menlo,monospace;white-space:pre}
.oc .steps{counter-reset:s;list-style:none;padding:0}
.oc .steps li{counter-increment:s;position:relative;margin:0 0 14px;padding:16px 18px 16px 62px;border:1px solid rgba(127,127,127,.25);border-radius:16px}
.oc .steps li::before{content:counter(s);position:absolute;left:16px;top:14px;width:32px;height:32px;display:grid;place-items:center;border-radius:50%;background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff);font-weight:800}
.oc .steps b{display:block;margin-bottom:2px;font-size:17px}
.oc .btn{display:inline-block;margin:6px 8px 6px 0;padding:11px 22px;border-radius:999px;background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff);font-weight:700;text-decoration:none}
.oc .btn.alt{background:none;color:inherit;border:1px solid rgba(127,127,127,.4)}
.oc table{width:100%;border-collapse:collapse;margin:8px 0}
.oc th{text-align:left;font-size:12px;letter-spacing:.07em;text-transform:uppercase;padding:0 10px 6px 0;opacity:.7}
.oc td{padding:9px 10px 9px 0;border-top:1px solid rgba(127,127,127,.25);vertical-align:top}
.oc td:first-child{white-space:nowrap;font-weight:600}
.oc .note{padding:14px 18px;border-radius:14px;background:rgba(127,127,127,.12)}
</style>`

func openCrawlingPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	st := statsJSON()
	pages, _ := st["pages"].(int)
	sites, _ := st["sites"].(int)
	body := openCrawlCSS + fmt.Sprintf(`<div class=oc>
<h1>Open crawling</h1>
<p class=lead>Anyone can add a website to Flowsearch. It is free, and there is no review and no payment. This page explains the ways in, what the crawler does on a site, and how to keep it out.</p>
<p><a class=btn href="/webmaster">Add your site</a><a class="btn alt" href="/developers">API</a></p>
<p class=note>Flowsearch holds %s pages from %s websites today.</p>
<p>Want to help crawl with your own computer? Read the guide for <a href="/crawling">contributors and operators</a>.</p>

<h2 id="quick">Add a site in four steps</h2>
<ol class=steps>
<li><b>Make a webmaster account</b>Go to <a href="/webmaster">/webmaster</a> and sign up with a name and a password. An account can hold up to 120 sites.</li>
<li><b>Submit the address</b>Type the website, for example <code>example.com</code>, and submit it. Flowsearch first checks that the site is public and answers. A site that does not answer is not accepted.</li>
<li><b>The crawl starts by itself</b>A crawl of the site is queued right away (it runs on Scrapy Cloud) and starts within about half an hour. Pages show up in search as they are sent.</li>
<li><b>Check how it went</b>Press <b>Check your site</b> in the webmaster tools. It shows how many pages are indexed, whether the site is on the crawl list, and lists some of its pages.</li>
</ol>

<h2 id="ways">All the ways a site gets in</h2>
<table><tr><th>Way</th><th>What happens</th></tr>
<tr><td>Submit the site</td><td>Puts the site on the crawl list and starts a crawl. A listed site is crawled again about once a week.</td></tr>
<tr><td>Submit a sitemap</td><td>In the webmaster tools, give the address of a sitemap, for example <code>https://example.com/sitemap.xml</code>, and its pages are queued.</td></tr>
<tr><td>Ask for a new crawl</td><td>For a site that is already listed, or for a single page that has changed, use the recrawl buttons in the webmaster tools.</td></tr>
<tr><td>Be linked</td><td>The main crawler also follows links from sites it already knows, so a site can be found without being submitted.</td></tr>
<tr><td>Forums</td><td>Open Lemmy and Discourse forums are read by a separate forum crawler. Their posts go to the Forums tab.</td></tr></table>

<h2 id="how">What the crawler does on your site</h2>
<ol>
<li>It reads <code>/robots.txt</code> first. A page that robots.txt disallows for the crawler is never read. If robots.txt asks crawlers to stay away completely, the whole site is skipped.</li>
<li>It looks for a list of pages in this order: an <code>/llms.txt</code> file, then a sitemap, then a MediaWiki API if the site is a wiki. Otherwise it follows the links on the pages.</li>
<li>It sends the title, the description and the text needed for search to the index.</li>
<li>It takes a screenshot of the front page, and of result pages, for the screenshot gallery and the previews in search.</li>
</ol>

<h3>The name of the crawler</h3>
<p>The crawler identifies itself as <code>MySearchBot</code>. The full name is <code>MySearchBot/0.1 (hobby search engine; obeys robots.txt)</code>. Use <code>MySearchBot</code> in robots.txt.</p>

<h2 id="robots">Help or block it with robots.txt</h2>
<h3>Let it in</h3><pre>User-agent: MySearchBot
Allow: /

Sitemap: https://example.com/sitemap.xml</pre>
<h3>Keep it out of a part of the site</h3><pre>User-agent: MySearchBot
Disallow: /private/
Disallow: /search</pre>
<h3>Keep it out completely</h3><pre>User-agent: MySearchBot
Disallow: /</pre>
<p>Changes are picked up the next time the site is crawled. To have pages that are already in the index removed, see below.</p>

<h2 id="tips">Make a site easy to index</h2>
<ul>
<li>Give every page its own address and a <b>title</b> that says what the page is.</li>
<li>Add a <b>description</b>: <code>&lt;meta name="description" content="…"&gt;</code>.</li>
<li>Publish a <b>sitemap</b> and name it in robots.txt, or put an <code>/llms.txt</code> file in the root: a short description of the site and a list of the important pages.</li>
<li>Make the text readable without JavaScript. The crawler reads the HTML it is given.</li>
<li>Link your pages to each other, so every page can be reached from the front page.</li>
</ul>

<h2 id="remove">Take a site or a page out</h2>
<ul>
<li><b>A whole site:</b> in the webmaster tools open <b>Check your site</b>, then <b>Remove or restore this site</b>. Removing hides the site from results; restoring brings it back.</li>
<li><b>Personal information:</b> <a href="/webmaster/remove">/webmaster/remove</a> removes a page that shows private data. No account is needed.</li>
<li><b>Screenshots:</b> the webmaster tools can switch off screenshots of your site.</li>
<li><b>Keep the crawler out:</b> a robots.txt that disallows <code>MySearchBot</code>.</li>
</ul>

<h2 id="data">What Flowsearch does with the pages</h2>
<p>Pages are searchable at <a href="/">flowsearch.org</a> and in the <a href="/developers">API</a>. A daily list of new pages (address, host, title and description, no page text) is published as a <a href="/data">data dump</a>. The <a href="/privacy">privacy page</a> lists everything that is stored.</p>

<h2 id="source">Open source</h2>
<p>The crawler, the index and this website are open source under the AGPL-3.0: <a href="https://github.com/Luishae07/flowsearch-source">github.com/Luishae07/flowsearch-source</a>. You can read exactly what the crawler does.</p>

<h2 id="faq">Questions</h2>
<h3>How long until my pages are in search?</h3><p>The first pages can appear within minutes of submitting. A large site takes longer, because it is read page by page.</p>
<h3>Does it cost anything?</h3><p>No. There are no paid places and no way to pay for a better rank.</p>
<h3>Can I add a site that is not mine?</h3><p>Yes, if it is a public website. The owner can always remove it again.</p>
<h3>Why is my site not showing?</h3><p>Use <b>Check your site</b>. Common reasons: robots.txt disallows <code>MySearchBot</code>, the site needs JavaScript to show any text, the site is not reachable from the internet, or the owner removed it.</p>
<p><a class=btn href="/webmaster">Add your site</a></p>
</div>`, humanN(pages), humanN(sites))
	fmt.Fprint(w, page("Open crawling - Flowsearch", "", body))
}

func init() { http.HandleFunc("/opencrawling", openCrawlingPage) }
