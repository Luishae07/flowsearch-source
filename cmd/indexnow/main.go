// indexnow tells the IndexNow search engines (Bing and others) about addresses that are new in the sitemap.
// Run once a day by flowsearch-indexnow.timer. Each address is sent once.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	site    = "https://flowsearch.org"
	key     = "7d9751ff7ea4d9b497d1ec3cb5a11a66" // public by design: served at /<key>.txt
	sitemap = "http://127.0.0.1:8812/sitemap.xml"
	sent    = "/media/data/mysearch/indexnow-sent.txt"
)

func main() {
	client := &http.Client{Timeout: 60 * time.Second}
	res, err := client.Get(sitemap)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	var set struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if res.StatusCode != 200 {
		log.Fatal("sitemap: ", res.Status)
	}
	if err := xml.NewDecoder(res.Body).Decode(&set); err != nil {
		log.Fatal(err)
	}

	done := map[string]bool{}
	if f, err := os.Open(sent); err == nil {
		s := bufio.NewScanner(f)
		for s.Scan() {
			done[s.Text()] = true
		}
		f.Close()
	}
	var fresh []string
	for _, u := range set.URLs {
		if strings.HasPrefix(u.Loc, site+"/") && !done[u.Loc] && len(fresh) < 10000 {
			done[u.Loc] = true
			fresh = append(fresh, u.Loc)
		}
	}
	if len(fresh) == 0 {
		fmt.Println("nothing new")
		return
	}

	body, _ := json.Marshal(map[string]any{"host": strings.TrimPrefix(site, "https://"), "key": key,
		"keyLocation": site + "/" + key + ".txt", "urlList": fresh})
	req, _ := http.NewRequest("POST", "https://api.indexnow.org/indexnow", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "flowsearch-indexnow/1.0")
	answer, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer answer.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(answer.Body, 500))
	if answer.StatusCode != 200 && answer.StatusCode != 202 { // 202: taken, the key is checked later
		log.Fatalf("IndexNow answered %s %s", answer.Status, text)
	}
	f, err := os.OpenFile(sent, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	for _, u := range fresh {
		fmt.Fprintln(f, u)
	}
	fmt.Printf("sent %d addresses, IndexNow answered %s\n", len(fresh), answer.Status)
}
