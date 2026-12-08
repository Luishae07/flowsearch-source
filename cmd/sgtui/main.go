// sg: a terminal search for Flowsearch. Type, Enter to search, arrows to move, n/p for pages, g for German, q to quit.
// Plain Go standard library. Server: $Flowsearch_URL, default http://127.0.0.1:8812
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

type result struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Host        string `json:"host"`
	Description string `json:"description"`
	Snippet     string `json:"snippet"`
}

type answer struct {
	Total      int      `json:"total"`
	Pages      int      `json:"pages"`
	TookMs     int      `json:"took_ms"`
	DidYouMean string   `json:"did_you_mean"`
	Results    []result `json:"results"`
}

var (
	base   = "http://127.0.0.1:8812"
	client = &http.Client{Timeout: 20 * time.Second}

	query    string
	editing  = true
	res      []result
	total    int
	pages    int
	took     int
	dym      string
	page     = 1
	sel      int
	status   = "Type a search and press Enter."
	german   bool
	showAI   = true
	aiText   string
	aiBusy   bool
	seq      int
	aiCancel context.CancelFunc
	events   = make(chan func(), 256)

	reading   bool
	readTitle string
	readURL   string
	readHow   string
	readText  string
	readTop   int
)

func get(path string, params url.Values) (*http.Response, error) {
	if german {
		params.Set("lang", "de")
	}
	return client.Get(base + path + "?" + params.Encode())
}

func search(p int) {
	if strings.TrimSpace(query) == "" {
		return
	}
	seq++
	my, q := seq, query
	page, status = p, "Searching…"
	if aiCancel != nil {
		aiCancel()
	}
	if p == 1 {
		aiText = ""
	}
	go func() {
		resp, err := get("/api/v1/search", url.Values{"q": {q}, "page": {fmt.Sprint(p)}, "per_page": {"10"}})
		var a answer
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				err = fmt.Errorf("server said %d", resp.StatusCode)
			} else {
				err = json.NewDecoder(resp.Body).Decode(&a)
			}
		}
		events <- func() {
			if my != seq {
				return
			}
			if err != nil {
				status = "Error: " + err.Error()
				return
			}
			res, total, pages, took, dym, sel, editing = a.Results, a.Total, a.Pages, a.TookMs, a.DidYouMean, 0, false
			status = ""
			if total == 0 {
				status, editing = "Nothing found.", true
			}
			if p == 1 && total > 0 && showAI {
				startAI(q, my)
			}
		}
	}()
}

// startAI streams the AI summary (JSON lines) into aiText.
func startAI(q string, my int) {
	ctx, cancel := context.WithCancel(context.Background())
	aiCancel, aiBusy = cancel, true
	go func() {
		defer func() {
			events <- func() {
				if my == seq {
					aiBusy = false
				}
			}
		}()
		req, _ := http.NewRequestWithContext(ctx, "GET", base+"/api/ai?"+func() string {
			v := url.Values{"q": {q}}
			if german {
				v.Set("lang", "de")
			}
			return v.Encode()
		}(), nil)
		resp, err := (&http.Client{}).Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var l struct {
				Delta string `json:"delta"`
			}
			if json.Unmarshal(sc.Bytes(), &l) == nil && l.Delta != "" {
				d := l.Delta
				events <- func() {
					if my == seq {
						aiText += d
					}
				}
			}
		}
	}()
}

func openReader(r result) {
	reading, readTitle, readURL, readHow, readText, readTop = true, r.Title, r.URL, "loading…", "", 0
	my := r.URL
	go func() {
		t, x, how, err := loadPage(my)
		events <- func() {
			if !reading || readURL != my {
				return
			}
			if err != nil {
				readHow, readText = "could not load", err.Error()
				return
			}
			if t != "" {
				readTitle = t
			}
			readHow, readText = how, x
		}
	}()
}

// ---------------------------------------------------------------- drawing

const (
	bold = "\033[1m"
	dim  = "\033[2m"
	inv  = "\033[7m"
	cyan = "\033[36m"
	amb  = "\033[38;5;215m"
	off  = "\033[0m"
)

func trunc(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

func wrap(s string, w int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > w {
				out = append(out, line)
				line = ""
			}
			if line != "" {
				line += " "
			}
			line += word
		}
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func drawReader(w, h int) {
	lines := []string{amb + bold + " " + trunc(readTitle, w-2) + off, cyan + " " + trunc(readURL, w-2) + off, dim + " " + readHow + off, ""}
	body := wrap(readText, w-2)
	room := h - len(lines) - 1
	if readTop > len(body)-room {
		readTop = max(len(body)-room, 0)
	}
	for i := readTop; i < len(body) && i < readTop+room; i++ {
		lines = append(lines, " "+body[i])
	}
	for len(lines) < h-1 {
		lines = append(lines, "")
	}
	pct := 100
	if len(body) > room {
		pct = 100 * (readTop + room) / len(body)
	}
	lines = append(lines[:h-1], dim+" ↑↓ scroll · space/b page · o browser · Esc back"+"   "+itoa(pct)+"%"+off)
	var b strings.Builder
	b.WriteString("\033[?25l\033[H")
	for _, l := range lines {
		b.WriteString(l + "\033[K\r\n")
	}
	os.Stdout.WriteString(strings.TrimSuffix(b.String(), "\r\n"))
}

func itoa(n int) string { return fmt.Sprint(n) }

func draw() {
	w, h := size()
	if reading {
		drawReader(w, h)
		return
	}
	var lines []string
	cursor := ""
	if editing {
		cursor = inv + " " + off
	}
	lang := ""
	if german {
		lang = dim + "  [Deutsch]" + off
	}
	lines = append(lines, amb+bold+" Flowsearch "+off+" "+trunc(query, w-20)+cursor+lang)
	info := status
	if info == "" && total > 0 {
		info = fmt.Sprintf("%s results · %.3f s · page %d of %d", commas(total), float64(took)/1000, page, max(pages, 1))
		if dym != "" {
			info += " · did you mean: " + dym
		}
	}
	lines = append(lines, dim+" "+trunc(info, w-2)+off)
	if showAI && aiText != "" {
		al := wrap(strings.ReplaceAll(aiText, "```", ""), w-4)
		if len(al) > 7 {
			al = append(al[:6], trunc(al[6], w-5)+"…")
		}
		lines = append(lines, dim+" ┌ AI summary"+off)
		for _, l := range al {
			lines = append(lines, " │ "+l)
		}
		lines = append(lines, dim+" └"+off)
	}
	room := h - len(lines) - 2
	first := 0
	for first < sel && (sel-first+1)*3 > room {
		first++
	}
	for i := first; i < len(res) && (i-first+1)*3 <= room; i++ {
		r := res[i]
		title := trunc(strings.TrimSpace(r.Title), w-4)
		u := trunc(r.URL, w-4)
		snip := trunc(strings.Join(strings.Fields(firstNonEmpty(r.Snippet, r.Description)), " "), w-4)
		mark := "  "
		if i == sel && !editing {
			mark = amb + "▌ " + off
			title = bold + title + off
		}
		lines = append(lines, mark+title, "  "+cyan+u+off, "  "+dim+snip+off)
	}
	for len(lines) < h-2 {
		lines = append(lines, "")
	}
	foot := " ↑↓ move · Enter read here · n/p page · / edit · o browser · a AI · g German · q quit"
	if editing {
		foot = " Enter search · ↓ results · Ctrl+U clear · Esc to results"
	}
	sel2 := ""
	if len(res) > 0 && sel < len(res) {
		sel2 = " " + trunc(res[sel].URL, w-2)
	}
	lines = append(lines[:h-2], cyan+sel2+off, dim+foot+off)
	var b strings.Builder
	b.WriteString("\033[?25l\033[H")
	for _, l := range lines {
		b.WriteString(l + "\033[K\r\n")
	}
	os.Stdout.WriteString(strings.TrimSuffix(b.String(), "\r\n"))
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func commas(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// ---------------------------------------------------------------- keys

func handle(k string) bool {
	if reading {
		_, h := size()
		page := max(h-6, 3)
		switch k {
		case "esc", "backspace", "left", "q":
			reading = false
		case "ctrl-c":
			return false
		case "down", "j":
			readTop++
		case "up", "k":
			readTop = max(readTop-1, 0)
		case "pgdn", " ", "right":
			readTop += page
		case "pgup", "b":
			readTop = max(readTop-page, 0)
		case "g":
			readTop = 0
		case "G":
			readTop = 1 << 30
		case "o":
			openOutside(readURL)
		}
		return true
	}
	if editing {
		switch k {
		case "enter":
			search(1)
		case "down", "esc":
			if len(res) > 0 {
				editing = false
			}
		case "backspace":
			if r := []rune(query); len(r) > 0 {
				query = string(r[:len(r)-1])
			}
		case "ctrl-u":
			query = ""
		case "ctrl-c":
			return false
		default:
			if utf8.RuneCountInString(k) == 1 && k >= " " {
				query += k
			}
		}
		return true
	}
	switch k {
	case "q", "ctrl-c":
		return false
	case "down", "j":
		if sel < len(res)-1 {
			sel++
		}
	case "up", "k":
		if sel > 0 {
			sel--
		}
	case "n", "right", "pgdn":
		if page < pages {
			search(page + 1)
		}
	case "p", "left", "pgup":
		if page > 1 {
			search(page - 1)
		}
	case "/", "i":
		editing = true
	case "enter", "v":
		if sel < len(res) {
			openReader(res[sel])
		}
	case "a":
		showAI = !showAI
		if showAI && aiText == "" && !aiBusy && len(res) > 0 && page == 1 {
			startAI(query, seq)
		}
	case "g":
		german = !german
		search(1)
	case "o":
		if sel < len(res) {
			openOutside(res[sel].URL)
		}
	}
	return true
}

func openOutside(u string) {
	cmd := "xdg-open"
	if runtime.GOOS == "darwin" {
		cmd = "open"
	}
	exec.Command(cmd, u).Start()
}

func readKeys(out chan<- string) {
	buf := make([]byte, 64)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			close(out)
			return
		}
		b := buf[:n]
		for len(b) > 0 {
			switch {
			case b[0] == 0x1b && len(b) >= 3 && b[1] == '[':
				switch b[2] {
				case 'A':
					out <- "up"
				case 'B':
					out <- "down"
				case 'C':
					out <- "right"
				case 'D':
					out <- "left"
				case '5', '6':
					if len(b) >= 4 && b[3] == '~' {
						out <- map[byte]string{'5': "pgup", '6': "pgdn"}[b[2]]
					}
				}
				i := 2
				for i < len(b) && (b[i] < 0x40 || b[i] > 0x7e) {
					i++
				}
				b = b[min(i+1, len(b)):]
			case b[0] == 0x1b:
				out <- "esc"
				b = b[1:]
			case b[0] == '\r' || b[0] == '\n':
				out <- "enter"
				b = b[1:]
			case b[0] == 0x7f || b[0] == 0x08:
				out <- "backspace"
				b = b[1:]
			case b[0] == 3:
				out <- "ctrl-c"
				b = b[1:]
			case b[0] == 21:
				out <- "ctrl-u"
				b = b[1:]
			case b[0] < 0x20:
				b = b[1:]
			default:
				r, sz := utf8.DecodeRune(b)
				out <- string(r)
				b = b[sz:]
			}
		}
	}
}

func main() {
	if u := os.Getenv("Flowsearch_URL"); u != "" {
		base = strings.TrimRight(u, "/")
	}
	if os.Getenv("Flowsearch_AI") == "0" {
		showAI = false
	}
	var words []string
	for _, a := range os.Args[1:] {
		if a == "--no-ai" {
			showAI = false
		} else {
			words = append(words, a)
		}
	}
	query = strings.Join(words, " ")
	restore, err := rawMode()
	if err != nil {
		fmt.Println("sg needs a terminal:", err)
		return
	}
	os.Stdout.WriteString("\033[?1049h")
	defer func() { os.Stdout.WriteString("\033[?25h\033[?1049l"); restore() }()
	keys := make(chan string, 64)
	go readKeys(keys)
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	if query != "" {
		search(1)
	}
	tick := time.NewTicker(100 * time.Millisecond)
	for {
		draw()
		select {
		case k, ok := <-keys:
			if !ok || !handle(k) {
				return
			}
		case f := <-events:
			f()
		case <-winch:
		case <-tick.C:
		}
	}
}
