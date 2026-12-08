package main

import (
	"context"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Reader view: the page opens inside the terminal as plain text. If Playwright is found on this machine, the
// page is rendered by it first (so pages that need JavaScript work); otherwise the HTML is fetched and cleaned.

var (
	pwOnce sync.Once
	pwPath string // NODE_PATH that makes require('playwright') work; empty = not found
)

func detectPlaywright() bool {
	pwOnce.Do(func() {
		if _, err := exec.LookPath("node"); err != nil {
			return
		}
		var paths []string
		if out, err := exec.Command("npm", "root", "-g").Output(); err == nil {
			paths = append(paths, strings.TrimSpace(string(out)))
		}
		paths = append(paths, os.Getenv("NODE_PATH"), "/usr/lib/node_modules", "/usr/local/lib/node_modules")
		for _, p := range paths {
			if p == "" {
				continue
			}
			cmd := exec.Command("node", "-e", "require('playwright')")
			cmd.Env = append(os.Environ(), "NODE_PATH="+p)
			if cmd.Run() == nil {
				pwPath = p
				return
			}
		}
	})
	return pwPath != ""
}

const pwScript = `const {chromium}=require('playwright');
(async()=>{const b=await chromium.launch();const p=await b.newPage();
await p.goto(process.argv[1],{waitUntil:'domcontentloaded',timeout:20000});
await p.waitForTimeout(1500);
const t=await p.evaluate(()=>document.body?document.body.innerText:'');
console.log(JSON.stringify({title:await p.title(),text:t.slice(0,200000)}));await b.close()})().catch(e=>{console.error(e.message);process.exit(1)})`

// loadPage returns the title and text of a page, and how it was made.
func loadPage(u string) (title, text, how string, err error) {
	if detectPlaywright() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "node", "-e", pwScript, u)
		cmd.Env = append(os.Environ(), "NODE_PATH="+pwPath)
		if out, e := cmd.Output(); e == nil {
			var r struct{ Title, Text string }
			if json.Unmarshal(out, &r) == nil && strings.TrimSpace(r.Text) != "" {
				return r.Title, r.Text, "rendered with Playwright", nil
			}
		}
	}
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; sg225-tui)")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	title, text = htmlToText(string(b))
	return title, text, "plain text (no Playwright found)", nil
}

var (
	reDrop  = regexp.MustCompile(`(?is)<(script|style|noscript|svg|head|template)\b.*?</(script|style|noscript|svg|head|template)>`)
	reTitle = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reBlock = regexp.MustCompile(`(?i)</?(p|div|br|tr|table|ul|ol|section|article|header|footer|nav|main|pre|blockquote|h[1-6]|form|hr)\b[^>]*>`)
	reLi    = regexp.MustCompile(`(?i)<li\b[^>]*>`)
	reTag   = regexp.MustCompile(`(?s)<[^>]*>`)
	reBlank = regexp.MustCompile(`\n{3,}`)
)

func htmlToText(s string) (title, text string) {
	if m := reTitle.FindStringSubmatch(s); m != nil {
		title = strings.TrimSpace(html.UnescapeString(strings.Join(strings.Fields(m[1]), " ")))
	}
	s = reDrop.ReplaceAllString(s, "")
	s = reLi.ReplaceAllString(s, "\n• ")
	s = reBlock.ReplaceAllString(s, "\n")
	s = reTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	var out []string
	for _, l := range strings.Split(s, "\n") {
		out = append(out, strings.Join(strings.Fields(l), " "))
	}
	return title, strings.TrimSpace(reBlank.ReplaceAllString(strings.Join(out, "\n"), "\n\n"))
}
