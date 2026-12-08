package main

// Spelling fixes from a dictionary, in memory, so a typo is found in a fraction of a millisecond (asking the index to try every spelling one edit
// away took seconds). The dictionary is made of
//   - the system word lists (/usr/share/dict: English and German), and
//   - the commonest words of the index itself (brands, names and technical words that no word list has: "facebook", "kubernetes"). They are
//     collected in the background, a few at a time (the commonest words for every two-letter start), and kept in spell-dict.txt for a week.
// A search word that is NOT in the dictionary and has a dictionary word one edit away (a letter missing, extra, wrong, or two swapped) is a typo; of
// several candidates the commonest one wins.

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var spellSystemFiles = []string{"/usr/share/dict/american-english", "/usr/share/dict/ngerman"}

type spellDict struct {
	mu    sync.RWMutex
	score map[string]int // word -> how common (0: only in the system lists)
	byLen [32][]string
}

var sd = &spellDict{score: map[string]int{}}

func spellWordOK(w string) bool {
	if len(w) < 3 || len(w) > 24 {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] < 'a' || w[i] > 'z' {
			return false
		}
	}
	return true
}

func spellCacheFile() string { return fsData + "/spell-dict.txt" }

// spellLoad reads the system lists and the saved common words into the dictionary.
func spellLoad() {
	score := map[string]int{}
	for _, f := range spellSystemFiles {
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		for sc.Scan() {
			if w := strings.ToLower(sc.Text()); spellWordOK(w) {
				score[w] += 0
			}
		}
		fh.Close()
	}
	if fh, err := os.Open(spellCacheFile()); err == nil {
		sc := bufio.NewScanner(fh)
		for sc.Scan() {
			w, n, ok := strings.Cut(sc.Text(), " ")
			if v, err := strconv.Atoi(n); ok && err == nil && spellWordOK(w) {
				if v < 1 {
					v = 1
				}
				if v > score[w] {
					score[w] = v
				}
			}
		}
		fh.Close()
	}
	var byLen [32][]string
	for w := range score {
		byLen[len(w)] = append(byLen[len(w)], w)
	}
	sd.mu.Lock()
	sd.score, sd.byLen = score, byLen
	sd.mu.Unlock()
}

// spellBuild collects the commonest words of the index: for every two-letter start the commonest few hundred (the index service answers from its
// term lists; one start at a time with a pause, so searches do not notice).
func spellBuild() {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	var out strings.Builder
	n := 0
	for _, a := range letters {
		for _, b := range letters {
			words := ix.Suggest(string(a)+string(b), 400)
			for i, w := range words { // the list is ordered by how many pages have the word: the first is the commonest
				if spellWordOK(w) {
					out.WriteString(w + " " + strconv.Itoa(len(words)-i) + "\n")
					n++
				}
			}
			time.Sleep(150 * time.Millisecond)
		}
	}
	if n == 0 {
		return
	}
	tmp := spellCacheFile() + ".tmp"
	if os.WriteFile(tmp, []byte(out.String()), 0o644) == nil {
		os.Rename(tmp, spellCacheFile())
	}
}

func init() {
	go func() {
		spellLoad()
		time.Sleep(30 * time.Second) // the index client is set up at startup
		if st, err := os.Stat(spellCacheFile()); err != nil || time.Since(st.ModTime()) > 7*24*time.Hour {
			spellBuild()
			spellLoad()
		}
	}()
}

// spellEdit1: are a and b one edit apart (a letter missing, extra or wrong, or two next to each other swapped)?
func spellEdit1(a, b string) bool {
	la, lb := len(a), len(b)
	switch {
	case la == lb:
		i := 0
		for i < la && a[i] == b[i] {
			i++
		}
		if i == la {
			return false
		}
		if a[i+1:] == b[i+1:] { // one letter wrong
			return true
		}
		return i+1 < la && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:] // two swapped
	case la+1 == lb:
		return spellDel(a, b)
	case lb+1 == la:
		return spellDel(b, a)
	}
	return false
}

// spellDel: is short the same as long with one letter taken out?
func spellDel(short, long string) bool {
	i := 0
	for i < len(short) && short[i] == long[i] {
		i++
	}
	return short[i:] == long[i+1:]
}

var (
	sfMu    sync.Mutex
	sfCache = map[string]string{}
)

// dictFix: the commonest dictionary word one edit away from w, or "" (w is a dictionary word, too short, or has no such neighbour).
func dictFix(w string) string {
	if len(w) < 4 || len(w) > 20 || !spellWordOK(w) {
		return ""
	}
	sfMu.Lock()
	if r, ok := sfCache[w]; ok {
		sfMu.Unlock()
		return r
	}
	sfMu.Unlock()
	sd.mu.RLock()
	_, known := sd.score[w]
	best, bestS := "", -1
	if !known && len(sd.score) > 0 {
		for l := len(w) - 1; l <= len(w)+1; l++ {
			for _, c := range sd.byLen[l] {
				if s := sd.score[c]; s > bestS && spellEdit1(w, c) {
					best, bestS = c, s
				}
			}
		}
	}
	ready := len(sd.score) > 0
	sd.mu.RUnlock()
	if ready {
		sfMu.Lock()
		if len(sfCache) > 50000 {
			sfCache = map[string]string{}
		}
		sfCache[w] = best
		sfMu.Unlock()
	}
	return best
}
