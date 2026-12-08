package main

// POST /api/app-map?z=&y=&x=: Esri World Imagery for the Atlas phone apps, fetched with the account's key like the web maps
// (maptiles.go). The apps prove they are ours: the header X-Atlas-Time holds the current time (seconds since 1970) and
// X-Atlas-Sign the HMAC-SHA256 of that text, keyed with the 20-digit number built into the app
// (/srv/secrets/atlas_tile_number, never in the source code). A wrong or old signature gets 402. The same limit per
// visitor and minute as the websites; no limit per month.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const appClockSlack = 5 * 60 // seconds a signature stays good, in both directions (phone clocks differ a little)

func appSigned(when, sign string, now int64) bool {
	b, err := os.ReadFile(fsSecrets + "/atlas_tile_number")
	number := strings.TrimSpace(string(b))
	t, terr := strconv.ParseInt(when, 10, 64)
	got, herr := hex.DecodeString(sign)
	if err != nil || len(number) < 20 || terr != nil || herr != nil || t < now-appClockSlack || t > now+appClockSlack {
		return false
	}
	mac := hmac.New(sha256.New, []byte(number))
	mac.Write([]byte(when))
	return hmac.Equal(got, mac.Sum(nil))
}

func apiAppTile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if !appSigned(r.Header.Get("X-Atlas-Time"), r.Header.Get("X-Atlas-Sign"), time.Now().Unix()) {
		http.Error(w, "only for the Atlas apps", http.StatusPaymentRequired)
		return
	}
	n, ok := tileNumbers(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	sendEsriTile(w, r, n)
}

func init() { http.HandleFunc("/api/app-map", apiAppTile) }
