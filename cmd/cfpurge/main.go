// cfpurge takes the notes the web server leaves when a site's screenshot or privacy grade changed (web/purgenote.go)
// and drops that site's pages from Cloudflare's cache, so that the cached page is always the latest one.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	notes     = "/media/data/mysearch/purge"
	tokenFile = "/srv/secrets/cloudflare_account_token"
	site      = "https://flowsearch.org"
)

var web = &http.Client{Timeout: 30 * time.Second}

func call(method, path string, body, into any) error {
	token, err := os.ReadFile(tokenFile)
	if err != nil {
		return err
	}
	var send io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		send = bytes.NewReader(data)
	}
	r, err := http.NewRequest(method, "https://api.cloudflare.com/client/v4"+path, send)
	if err != nil {
		return err
	}
	r.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
	r.Header.Set("Content-Type", "application/json")
	answer, err := web.Do(r)
	if err != nil {
		return err
	}
	defer answer.Body.Close()
	if answer.StatusCode != 200 {
		return fmt.Errorf("Cloudflare answered %d", answer.StatusCode)
	}
	if into == nil {
		return nil
	}
	return json.NewDecoder(answer.Body).Decode(into)
}

func main() {
	zone := ""
	for ; ; time.Sleep(5 * time.Second) {
		if zone == "" {
			var found struct {
				Result []struct{ ID string }
			}
			if err := call("GET", "/zones?name=flowsearch.org", nil, &found); err != nil || len(found.Result) == 0 {
				log.Println("zone:", err)
				time.Sleep(time.Minute)
				continue
			}
			zone = found.Result[0].ID
		}
		entries, _ := os.ReadDir(notes)
		if len(entries) > 9 {
			entries = entries[:9] // at most 30 addresses in one request
		}
		if len(entries) == 0 {
			continue
		}
		files := []string{site + "/screenshots"}
		for _, e := range entries {
			name := url.PathEscape(e.Name())
			files = append(files, site+"/site/"+name, site+"/de/site/"+name)
		}
		if err := call("POST", "/zones/"+zone+"/purge_cache", map[string]any{"files": files}, nil); err != nil {
			log.Println("purge:", err) // the notes stay for the next round
			time.Sleep(time.Minute)
			continue
		}
		for _, e := range entries {
			os.Remove(notes + "/" + e.Name())
		}
		log.Printf("dropped the cached pages of %d sites", len(entries))
	}
}
