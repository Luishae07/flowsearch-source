package main

// Screenshots come from our own browser in dark mode (../darkshot). The web server may not start programs of its own
// accord: it leaves the address in a queue folder, and the flowsearch-darkshot service takes the picture in its cage.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func darkShot(address string) ([]byte, error) { return darkShotFrom("queue", address) }

// German pages have their own screenshots (Swiss exit, German language), made when a visitor's browser first asks for
// one, and again when the ordinary one is newer. Until then the ordinary one is shown.
var (
	deShotMu    sync.Mutex
	deShotTried = map[string]time.Time{}
	deShotLine  = make(chan struct{}, 10)
)

func deShotFile(host string) string { return fsShots + "/de/" + host + ".jxl" }

// germanShot: the German screenshot of a site if there is one, else base. Only for sites that already have a screenshot.
func germanShot(r *http.Request, host, base string) (string, bool) {
	de := deShotFile(host)
	d, err := os.Stat(de)
	b, errBase := os.Stat(base)
	if errBase == nil && (err != nil || d.ModTime().Before(b.ModTime())) && shotBrowser(r) {
		queueGermanShot(host)
	}
	if err == nil {
		return de, true
	}
	return base, false
}

func queueGermanShot(host string) {
	deShotMu.Lock()
	defer deShotMu.Unlock()
	if t, ok := deShotTried[host]; ok && time.Since(t) < 24*time.Hour {
		return
	}
	select {
	case deShotLine <- struct{}{}:
	default:
		return // the line is full: a later visit asks again
	}
	if len(deShotTried) > 50000 {
		deShotTried = map[string]time.Time{}
	}
	deShotTried[host] = time.Now()
	go func() {
		defer func() { <-deShotLine }()
		if out, _ := shotOptedOut("https://" + host + "/"); out {
			os.Remove(deShotFile(host))
			return
		}
		img, err := darkShotFrom("queue-de", "https://"+host)
		if err != nil {
			log.Printf("German screenshot of %s: %v", host, err)
			return
		}
		if bot, _ := botCheckShot(img); bot {
			return
		}
		out, err := shotEncode(img)
		if err == nil {
			os.MkdirAll(fsShots+"/de", 0o755)
			err = os.WriteFile(deShotFile(host), out, 0o644)
		}
		if err != nil {
			log.Printf("German screenshot of %s: %v", host, err)
		}
	}()
}

func darkShotFrom(line, address string) ([]byte, error) { return darkShotFromFirst(line, address, false) }

// darkShotFromFirst: first = a person is waiting for this one (the "Sniff again" button): its file name starts with "0-", which the
// worker (darkshot/worker.py) takes before all others, so it does not wait behind the bulk lists.
func darkShotFromFirst(line, address string, first bool) ([]byte, error) {
	png, err := darkShotOnce(line, address, first)
	// some sites exist only with www (www.gesetze-im-internet.de answers, gesetze-im-internet.de does not exist): try that once
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "could not connect") && strings.HasPrefix(address, "https://") && !strings.HasPrefix(address, "https://www.") {
		if png2, err2 := darkShotOnce(line, "https://www."+strings.TrimPrefix(address, "https://"), first); err2 == nil {
			return png2, nil
		}
	}
	return png, err
}

func darkShotOnce(line, address string, first bool) ([]byte, error) {
	queue := fsData + "/darkshots/" + line
	if err := os.MkdirAll(queue, 0o755); err != nil {
		return nil, err
	}
	b := make([]byte, 12)
	rand.Read(b)
	job := queue + "/" + hex.EncodeToString(b)
	if first {
		job = queue + "/0-" + hex.EncodeToString(b)
	}
	if err := os.WriteFile(job+".new", []byte(address), 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(job+".new", job+".url"); err != nil {
		return nil, err
	}
	defer func() {
		for _, ext := range []string{".url", ".png", ".err"} {
			os.Remove(job + ext)
		}
	}()
	for end := time.Now().Add(4 * time.Minute); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		if png, err := os.ReadFile(job + ".png"); err == nil {
			return png, nil
		}
		if why, err := os.ReadFile(job + ".err"); err == nil {
			return nil, errors.New("no screenshot: " + strings.TrimSpace(string(why)))
		}
	}
	return nil, errors.New("no screenshot: the screenshot service did not answer in time")
}
