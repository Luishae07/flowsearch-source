package main

// Previews come from the Wayback Machine: the newest screenshot the Internet Archive holds of the page (it has one only
// for some pages, and it can be old). Such a preview is marked with a ".wb" file next to the picture, and the results
// page says "Saved copy" when you point at it. Only the page's address goes to archive.org.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var waybackHTTP = &http.Client{Timeout: 20 * time.Second}

var (
	archiveMu   sync.Mutex
	archiveNext time.Time
)

// archiveGet asks archive.org, at most once a second.
func archiveGet(address string) ([]byte, error) {
	archiveMu.Lock()
	if wait := time.Until(archiveNext); wait > 0 {
		time.Sleep(wait)
	}
	archiveNext = time.Now().Add(time.Second)
	archiveMu.Unlock()
	req, _ := http.NewRequest("GET", address, nil)
	req.Header.Set("User-Agent", "MySearchBot/1.0 (+https://flowsearch.org)")
	resp, err := waybackHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("archive.org answered %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 12<<20))
}

// archivedShot is the newest screenshot of the page (address without "https://") that the Wayback Machine holds.
func archivedShot(page string) ([]byte, error) {
	page = strings.TrimPrefix(strings.TrimPrefix(page, "https://"), "http://")
	if !strings.Contains(page, "/") {
		page += "/"
	}
	list, err := archiveGet("https://web.archive.org/cdx/search/cdx?url=" + url.QueryEscape("web.archive.org/screenshot/http://"+page) +
		"&filter=mimetype:image/png&limit=-1&fastLatest=true")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(list)), "\n")
	fields := strings.Fields(lines[len(lines)-1]) // key, time, address, kind, ...
	if len(fields) < 3 || len(fields[1]) != 14 || !strings.HasPrefix(fields[2], "http") {
		return nil, errNoSavedCopy
	}
	return archiveGet("https://web.archive.org/web/" + fields[1] + "im_/" + fields[2])
}

// waybackTarget is where the newest saved copy of the page can be opened, in the form buShot takes
// ("web.archive.org/web/<timestamp>if_/<address>", the if_ form has no archive toolbar), or "" if the archive has none.
func waybackTarget(raw string) string {
	resp, err := waybackHTTP.Get("https://archive.org/wayback/available?url=" + url.QueryEscape(raw))
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var v struct {
		Archived struct {
			Closest struct {
				Available bool   `json:"available"`
				Status    string `json:"status"`
				Timestamp string `json:"timestamp"`
			} `json:"closest"`
		} `json:"archived_snapshots"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&v) != nil {
		return ""
	}
	c := v.Archived.Closest
	if !c.Available || c.Status != "200" || len(c.Timestamp) != 14 {
		return ""
	}
	return "web.archive.org/web/" + c.Timestamp + "if_/" + raw
}

// savedCopyShot: no pictures of Wayback copies are taken any more (since 2026-12-05).
func savedCopyShot(raw string) ([]byte, error) {
	return nil, errNoSavedCopy
}

func markSavedCopy(path string, saved bool) {
	if saved {
		os.WriteFile(path, nil, 0o644)
	} else {
		os.Remove(path)
	}
}

// savedCopyTitle is the tooltip of a preview that comes from the Wayback Machine, or "".
func savedCopyTitle(marker string) string {
	if _, err := os.Stat(marker); err == nil {
		return ` title="Saved copy from the Wayback Machine, not the live page"`
	}
	return ""
}
