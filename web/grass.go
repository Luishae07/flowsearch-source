package main

// Touch grass: a client that was caught behaving like a program gets a link that suggests going outside. Only two
// totals are kept (how often the link was shown, how often it was followed), no addresses: <data>/abuse/grass.json.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	grassVideo = "https://www.youtube.com/results?search_query=how+to+touch+grass"
	grassLink  = `<p><a href="/touch-grass" rel="nofollow noreferrer" style="color:#7ddf7d;font-size:22px">&#127793; Click here to learn how to touch grass</a></p>`
)

// one of these plays on the block page, picked by chance: the Napoleon "there is nothing we can do" hour, the GTA V
// trailer, "How To Make A CPU" (RobertElderSoftware), "I trained AI on 37,000,000 CS2 chats" (FaceDev),
// "Scammers Can't Beat My 20-Factor Auth Trap" (Kitboga), "GTA 6 NPCs Have Superhuman Reflexes" (DevDrift),
// "I Built The PERFECT Productivity & Gaming Setup As a Jobless 22teen" (Zei), "Can AI Get Mad at You?" (Derk),
// "Roblox Lunar Client Is DANGEROUS..? (Spyware Drama)" (ThatBoredGamer), "LunariaOS | An Actual Linux Distribution."
// (LunariaOS, a short), "Why Do Airplanes Have Weird Headphone Jacks?" (ThioJoe), "How To Set Up Bazzite PROPERLY"
// (Zack Shutt), "I Made The Smallest (And Dumbest) LLM" (Codeically), "Juno Mission Launches to Jupiter" (NASA),
// "Apply to Become A NASA Astronaut" (NASA), "Rusty Chevrolet FULL SONG" (TheTenseCashew, a short),
// "16,000+ Reels a day" (Mowgli, a short about a bot farm), "How to Fly an Airplane (FLIGHT SIM USE ONLY)"
// (LuxPlanes, a short), "aura farming #ryanair" (Ryanair, a short)
var grassVideos = []string{"WvlCV4b9R1w", "QkkoHAzjnUs", "vuvckBQ1bME", "NadOCVWr05Y", "K6Pkx377L7Q", "T40Vf2PUA9g", "PePl5frODLc", "bhHdBnDparg", "BqO2SUCCu4o", "dLI2vhnQl3s", "I4VXkE0Uue4", "ZTf-wxtAdZU", "a7TOameRqoY", "EIyt5EBUlfM", "61S764A-TKo", "ubwhqbFze5k", "cF6guk8eIm0", "BdxYO30-yUE", "71GitW7GdeA"}

var (
	grassMu    sync.Mutex
	grassCount  struct{ Shown, Followed int }
	grassDirty  bool
	grassLoaded bool
)

func grassFile() string { return botsDir + "/grass.json" }

// grassLoad reads the saved totals once; grassMu must be held.
func grassLoad() {
	if !grassLoaded {
		grassLoaded = true
		if b, err := os.ReadFile(grassFile()); err == nil {
			json.Unmarshal(b, &grassCount)
		}
	}
}

func grassTotals() (shown, followed int) {
	grassMu.Lock()
	defer grassMu.Unlock()
	grassLoad()
	return grassCount.Shown, grassCount.Followed
}

// grassAdd counts; the file is written at most every few seconds, so a flood does not become a flood of writes.
func grassAdd(shown, followed int) {
	grassMu.Lock()
	defer grassMu.Unlock()
	grassLoad()
	grassCount.Shown += shown
	grassCount.Followed += followed
	if !grassDirty {
		grassDirty = true
		time.AfterFunc(5*time.Second, func() {
			grassMu.Lock()
			defer grassMu.Unlock()
			grassDirty = false
			if b, err := json.Marshal(grassCount); err == nil {
				os.WriteFile(grassFile(), b, 0o600)
			}
		})
	}
}

// grassBlock refuses a request and offers the grass.
func grassBlock(w http.ResponseWriter, status int, why string) {
	grassAdd(1, 0)
	videos, _ := json.Marshal(grassVideos)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html><html lang=en><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><meta name=robots content=noindex><title>Touch grass - Flowsearch</title><body style="background:#0b0d12;color:#eee;font:17px/1.6 system-ui,sans-serif;text-align:center;padding:15vh 20px"><h1>You have searched enough.</h1><p>%s</p><iframe id=v title="A video for you (YouTube)" allow="autoplay; encrypted-media; picture-in-picture; fullscreen" allowfullscreen referrerpolicy="strict-origin-when-cross-origin" style="width:min(640px,100%%);aspect-ratio:16/9;border:0;border-radius:14px"></iframe><script>const v=%s;document.getElementById("v").src="https://www.youtube-nocookie.com/embed/"+v[Math.random()*v.length|0]+"?autoplay=1&playsinline=1"</script>%s<p>Programs: use the <a style="color:#9cc4ff" href=/data>daily data dump</a> or a <a style="color:#9cc4ff" href="/developers#keys">free API key</a>.</p></body></html>`, why, videos, grassLink) // the video is picked in the browser, so one cached copy still varies
}
