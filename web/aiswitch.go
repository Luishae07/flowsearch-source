package main

// The AI switch. While the file ai-off exists in the data folder (/media/data/mysearch/ai-off), the generative AI features are off:
//   - the AI answer box above the results (/api/ai) shows nothing,
//   - AI mode (/chat, /api/ai-chat) says it is switched off, and its links (menu, home page, More page, mobile page) are hidden,
//   - the cache warm-up (/api/ai-warm) and the webmaster "AI explore" do nothing.
// The search itself, Jev's ordering of results, spelling and everything else keep working; nothing is deleted (the code, the saved answers and the key stay).
// TO SWITCH AI OFF:  touch /media/data/mysearch/ai-off        TO SWITCH IT ON AGAIN:  rm /media/data/mysearch/ai-off     (no restart is needed)

import (
	"os"
	"strings"
	"sync"
	"time"
)

var (
	aiSwMu  sync.Mutex
	aiSwAt  time.Time
	aiSwOn  = true
	aiOffAt = fsData + "/ai-off"
)

// aiEnabled: false while the file ai-off exists (looked at most every 2 seconds).
func aiEnabled() bool {
	aiSwMu.Lock()
	defer aiSwMu.Unlock()
	if time.Since(aiSwAt) > 2*time.Second {
		_, err := os.Stat(aiOffAt)
		aiSwOn, aiSwAt = err != nil, time.Now()
	}
	return aiSwOn
}

// aiOnly returns the html only while AI is on (for links and cards).
func aiOnly(html string) string {
	if aiEnabled() {
		return html
	}
	return ""
}

// homeTilesNow: the tiles of the home page, without the AI mode tile while AI is off.
func homeTilesNow() string {
	if aiEnabled() {
		return homeTiles
	}
	i := strings.Index(homeTiles, "<a class=tile href=/chat>")
	if i < 0 {
		return homeTiles
	}
	j := strings.Index(homeTiles[i+1:], "<a class=tile")
	if j < 0 {
		return homeTiles
	}
	return homeTiles[:i] + homeTiles[i+1+j:]
}
