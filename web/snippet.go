package main

// The answer box without a writing model. A passage of one of the top results is quoted word for word, with its source. Nothing is
// written or invented: ordinary code finds the passage (the words of the query, counted) and cuts it down to the sentence or two that
// hold the answer; Jev, which can only say yes or no, checks that the quote really answers the query, and that other results say the
// same. The box is shown only when at least two pages agree (or one page is almost certain). Otherwise there is no box at all.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

type quotePick struct {
	text, url, title string
	score, p         float64
	agree            []quotePick // every page that says the same, the quoted one first
}

var paraSplit = regexp.MustCompile(`\r?\n[ \t]*\r?\n`)
var quoteTagRe = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>|<[^>]{0,300}>`)
var sentRe = regexp.MustCompile(`(?s)(.*?[.!?]["”')\]]?)(\s+|$)`)

// cleanPageText: the stored text of a page can still hold markup; a quote must be plain words.
func cleanPageText(t string) string {
	return html.UnescapeString(quoteTagRe.ReplaceAllString(t, " "))
}

// stopWords: filler words of a question that a good passage does not have to contain ("what is a sitemap" needs "sitemap").
var stopWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the of in on at to for from by with and or is are was were be been it its this that these those what which who whom whose
		when where why how do does did can could should would will may might i you he she we they my your our their me us them about as into than
		der die das den dem des ein eine einen einem einer eines und oder ist sind war waren wird werden wurde wurden hat haben von zu im am an auf aus bei mit nach
		für über unter was wer wie wo wann warum welche welcher welches wieviel`) {
		stopWords[w] = true
	}
}

// looksLikeCode: CSS, JavaScript or JSON that ended up in a page's text.
func looksLikeCode(p string) bool {
	return strings.Count(p, "{") > 1 || strings.Count(p, ";") > 6 || strings.Count(p, "function") > 1 || strings.Contains(p, "<!") || strings.Contains(p, "&#")
}

// junkHosts: quiz, worksheet and homework sites, whose pages are lists of sentences, not answers.
var junkHosts = []string{"wordwall.net", "quizlet.com", "brainly.", "studocu.com", "coursehero.com", "chegg.com", "scribd.com", "studylib.net", "answers.com", "genial.ly", "kahoot.", "liveworksheets.com", "worksheetzone.org", "baamboozle.com"}

func junkHost(u string) bool {
	low := strings.ToLower(u)
	for _, h := range junkHosts {
		if strings.Contains(low, h) {
			return true
		}
	}
	return false
}

// quoteLooksBad: a quote that is a comma list, a quiz, a caption or a dictionary example block is not shown.
func quoteLooksBad(s string) bool {
	if strings.Count(s, ",") > len([]rune(s))/22 || strings.Count(s, "?") > 1 {
		return true
	}
	for _, m := range []string{"Credit:", "Photo:", "Image:", "Example Sentences", "Examples are provided", "Copyright", "Advertisement", "Read more", "Click here"} {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

// passagesOf cuts a page text into passages of 80 to 600 characters, ending on a sentence where it can. Shorter pieces (menu items,
// headings, button labels) are left out.
func passagesOf(text string) []string {
	var out []string
	for _, para := range paraSplit.Split(text, -1) {
		r := []rune(strings.Join(strings.Fields(para), " "))
		for len(r) >= 80 {
			if len(r) <= 600 {
				out = append(out, string(r))
				break
			}
			cut := 600
			for i := 600; i > 250; i-- {
				if (r[i-1] == '.' || r[i-1] == '!' || r[i-1] == '?') && r[i] == ' ' {
					cut = i
					break
				}
			}
			out = append(out, strings.TrimSpace(string(r[:cut])))
			r = []rune(strings.TrimSpace(string(r[cut:])))
		}
	}
	return out
}

func firstRune(s string) rune { r := []rune(s); return r[0] }
func lastRune(s string) rune  { r := []rune(s); return r[len(r)-1] }
func isWordRune(r rune) bool  { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// hasWord: low contains w as a whole word.
func hasWord(low, w string) bool {
	for i := 0; ; {
		j := strings.Index(low[i:], w)
		if j < 0 {
			return false
		}
		a, b := i+j, i+j+len(w)
		before := a == 0 || !isWordRune(lastRune(low[:a]))
		after := b >= len(low) || !isWordRune(firstRune(low[b:]))
		if before && after {
			return true
		}
		i = a + 1
	}
}

func termHits(s string, terms []string) int {
	low, n := strings.ToLower(s), 0
	for _, t := range terms {
		if hasWord(low, strings.ToLower(t)) {
			n++
		}
	}
	return n
}

// trimToAnswer cuts a passage down to the sentence that has most of the query's words, plus a neighbour when that helps, so the quote is
// one or two finished sentences and not a block of page text. A passage without a finished sentence gives "" (the stored text of a
// page is cut off after about 2,000 characters, so its last sentence is often unfinished).
func trimToAnswer(p string, terms []string) string {
	var sents []string
	rest := strings.TrimSpace(p)
	for rest != "" {
		loc := sentRe.FindStringSubmatchIndex(rest)
		if loc == nil {
			break
		}
		if s := strings.TrimSpace(rest[loc[2]:loc[3]]); len([]rune(s)) >= 20 {
			sents = append(sents, s)
		}
		rest = strings.TrimSpace(rest[loc[1]:])
	}
	if len(sents) == 0 {
		return ""
	}
	best, bh := 0, -1
	for i, s := range sents {
		if h := termHits(s, terms); h > bh {
			best, bh = i, h
		}
	}
	lo, hi := best, best
	if bh < len(terms) { // the sentence has not all the words: add the neighbour that has the most of them
		pi, ni := -1, -1
		if best > 0 {
			pi = termHits(sents[best-1], terms)
		}
		if best+1 < len(sents) {
			ni = termHits(sents[best+1], terms)
		}
		if ni >= pi && ni > 0 {
			hi = best + 1
		} else if pi > 0 {
			lo = best - 1
		}
	}
	out := strings.Join(sents[lo:hi+1], " ")
	if len([]rune(out)) > 450 {
		out = sents[best]
	}
	return out
}

// passageScore: how many of the query's words the passage has (0 to 1), lowered for passages that look like a menu or list.
func passageScore(p string, terms []string) float64 {
	low := strings.ToLower(p)
	hit, total := 0, 0
	for _, t := range terms {
		t = strings.ToLower(t)
		if len([]rune(t)) < 2 {
			continue
		}
		total++
		if hasWord(low, t) {
			hit++
		}
	}
	if total == 0 || hit == 0 {
		return 0
	}
	s := float64(hit) / float64(total)
	if strings.Count(p, "|") > 2 || strings.Count(p, " · ") > 2 || strings.Count(p, "»") > 2 {
		s *= 0.4
	}
	if !strings.ContainsAny(p[len(p)-1:], ".!?\"')") {
		s *= 0.85
	}
	if len([]rune(p)) < 120 {
		s *= 0.7
	}
	for _, m := range []string{"skip to", "cookie", "sign in", "log in", "subscribe", "accept all", "javascript", "all rights reserved", "©", "privacy policy", "newsletter"} {
		if strings.Contains(low, m) { // menu, banner or footer text
			s *= 0.4
			break
		}
	}
	return s
}

// jevAsk sends one yes/no question (the answer is the probability of yes).
func jevAsk(state, instr, yes, no string) (float64, error) {
	key := jevKeyValue()
	if key == "" {
		return 0, fmt.Errorf("no key")
	}
	body, _ := json.Marshal(map[string]any{"model": jevModel, "state": state, "questions": map[string]any{
		"q": map[string]any{"type": "noul", "instructions": instr, "criteria": map[string]string{"true": yes, "false": no}},
	}})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", jevURL, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := jevClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var out struct {
		Answers map[string]struct {
			Noul *float64 `json:"noul"`
		} `json:"answers"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&out) != nil {
		return 0, fmt.Errorf("jev: HTTP %d", resp.StatusCode)
	}
	a, ok := out.Answers["q"]
	if !ok || a.Noul == nil {
		return 0, fmt.Errorf("jev: no answer")
	}
	return *a.Noul, nil
}

// jevAnswers: the probability that the passage directly answers the query (not only uses the same words).
func jevAnswers(q, passage string) (float64, error) {
	return jevAsk("Query: "+clipRunes(q, 200)+"\n\nPassage from a web page:\n"+clipRunes(passage, 700),
		"Does the passage directly answer the query, so that a reader gets the answer from it (not only the same words)?",
		"it answers the query", "same words, but not an answer")
}

// jevSame: the probability that two passages give the same answer to the query.
func jevSame(q, a, b string) (float64, error) {
	return jevAsk("Query: "+clipRunes(q, 200)+"\n\nPassage A:\n"+clipRunes(a, 500)+"\n\nPassage B:\n"+clipRunes(b, 500),
		"Do passage A and passage B give the same answer to the query (the same fact, name, number or explanation)?",
		"they agree", "they differ or one says something else")
}

// snippetAnswer: the quote for a query, or false when no passage is good enough.
func snippetAnswer(q string, de bool) (quotePick, bool) {
	p, ok, _ := snippetAnswerDbg(q, de)
	return p, ok
}

// snippetAnswerDbg is snippetAnswer plus a short account of what it found and decided (shown only to the server's own token, ?dbg=1).
func snippetAnswerDbg(q string, de bool) (quotePick, bool, string) {
	var dbg strings.Builder
	allTerms, hits, _, _, _ := search(q, de)
	fmt.Fprintf(&dbg, "terms=%v hits=%d\n", allTerms, len(hits))
	var terms []string
	for _, t := range allTerms {
		if !stopWords[strings.ToLower(t)] {
			terms = append(terms, t)
		}
	}
	if len(terms) == 0 { // a query of only filler words: nothing to look for
		dbg.WriteString("only filler words\n")
		return quotePick{}, false, dbg.String()
	}
	// 1. the best passage of each of the top 5 results, cut down to the sentence that holds the answer
	var cands []quotePick
	for i := 0; i < len(hits) && i < 5; i++ {
		rec := hits[i].rec
		if junkHost(rec.URL) {
			fmt.Fprintf(&dbg, "result %d %s: skipped (quiz or worksheet site)\n", i+1, rec.URL)
			continue
		}
		text := cleanPageText(rec.full())
		best, bs := "", 0.0
		for _, p := range passagesOf(text) {
			if looksLikeCode(p) {
				continue
			}
			if s := passageScore(p, terms); s > bs {
				best, bs = p, s
			}
		}
		// the page's own description is often a one-line answer, and unlike the first 2,000 characters it is not a menu
		if d := strings.Join(strings.Fields(cleanPageText(rec.Description)), " "); len([]rune(d)) >= 60 && !looksLikeCode(d) {
			if s := passageScore(d, terms) * 1.15; s > bs {
				best, bs = d, s
			}
		}
		fmt.Fprintf(&dbg, "result %d %s: text %d chars, best passage score %.2f\n", i+1, rec.URL, len(text), bs)
		if bs < 0.5 { // low bar on purpose: Jev's yes or no is the real filter
			continue
		}
		if best = trimToAnswer(best, terms); best == "" {
			dbg.WriteString("  (no finished sentence in the best passage)\n")
			continue
		}
		if quoteLooksBad(best) {
			fmt.Fprintf(&dbg, "  (the quote looks like a list, a caption or a quiz: %s)\n", clipRunes(best, 80))
			continue
		}
		cands = append(cands, quotePick{text: best, url: rec.URL, title: firstNonEmpty(rec.Title, rec.URL), score: bs * (1 - 0.06*float64(i))})
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	if len(cands) > 4 {
		cands = cands[:4]
	}
	// 2. Jev checks all of them at the same time: does the quote answer the query?
	var wg sync.WaitGroup
	for i := range cands {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			p, err := jevAnswers(q, cands[i].text)
			if err != nil {
				p = -1
			}
			cands[i].p = p
		}(i)
	}
	wg.Wait()
	var pass []quotePick
	for _, c := range cands {
		fmt.Fprintf(&dbg, "jev answers? %.2f %s | %s\n", c.p, c.url, clipRunes(c.text, 140))
		if c.p >= 0.9 { // strict on purpose: a wrong or odd quote is worse than no box
			pass = append(pass, c)
		}
	}
	if len(pass) == 0 {
		return quotePick{}, false, dbg.String()
	}
	// the lead is the quote Jev is surest answers the query (the match score only breaks ties)
	sort.SliceStable(pass, func(a, b int) bool {
		if d := pass[a].p - pass[b].p; d > 0.005 || d < -0.005 {
			return pass[a].p > pass[b].p
		}
		return pass[a].score > pass[b].score
	})
	lead := pass[0]
	// 3. do the other pages say the same?
	same := make([]bool, len(pass))
	for i := 1; i < len(pass); i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			p, err := jevSame(q, lead.text, pass[i].text)
			same[i] = err == nil && p >= 0.8
			fmt.Fprintf(&dbg, "same as the lead? %.2f %s\n", p, pass[i].url)
		}(i)
	}
	wg.Wait()
	lead.agree = []quotePick{lead}
	for i := 1; i < len(pass); i++ {
		if same[i] {
			lead.agree = append(lead.agree, pass[i])
		}
	}
	if len(lead.agree) >= 2 || lead.p >= 0.97 { // two pages agree, or one is almost certain
		return lead, true, dbg.String()
	}
	dbg.WriteString("only one page, and not certain enough\n")
	return quotePick{}, false, dbg.String()
}
