// commonsimages collects the names, captions and credits of public-domain and CC0 photos from Wikimedia Commons for the
// picture search (web/nasaimages.go). No pictures are downloaded here. One request at a time; it can be stopped and
// started again.
//
//	commonsimages -out /media/data/commons-images/index/articles-commons.jsonl -max 200000
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var categories = []string{"Category:Featured pictures on Wikimedia Commons", "Category:Quality images", "Category:CC-Zero"}

var (
	tags = regexp.MustCompile(`<[^>]*>`)
	// pictures that do not belong in a search for everybody
	unfit = regexp.MustCompile(`(?i)\b(nude|nudity|naked|sex|sexual|porn\w*|erotic\w*|penis|vulva|vagina|genital\w*|breasts?|topless|bdsm|fetish\w*|corpses?|dead bod\w*|gore|execution\w*)\b`)
)

type field struct {
	Value any `json:"value"`
}

type answer struct {
	Continue map[string]any `json:"continue"`
	Error    *struct {
		Code, Info string
	} `json:"error"`
	Query struct {
		Pages map[string]struct {
			Title string `json:"title"`
			Info  []struct {
				Mime  string           `json:"mime"`
				Width int              `json:"width"`
				Page  string           `json:"descriptionurl"`
				Meta  map[string]field `json:"extmetadata"`
			} `json:"imageinfo"`
		} `json:"pages"`
	} `json:"query"`
}

func plain(f field, most int) string {
	s, _ := f.Value.(string)
	s = strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, " "))), " ")
	if r := []rune(s); len(r) > most {
		s = string(r[:most])
	}
	return s
}

func main() {
	out := flag.String("out", "articles-commons.jsonl", "where the records go")
	most := flag.Int("max", 200000, "how many pictures to keep")
	flag.Parse()

	seen, kept := map[string]bool{}, 0
	if f, err := os.Open(*out); err == nil {
		in := bufio.NewScanner(f)
		in.Buffer(nil, 1<<20)
		for in.Scan() {
			var r struct{ URL string }
			if json.Unmarshal(in.Bytes(), &r) == nil {
				seen[r.URL] = true
				kept++
			}
		}
		f.Close()
	}
	file, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	web := &http.Client{Timeout: 60 * time.Second}
	for n, category := range categories {
		state := *out + ".continue" + strconv.Itoa(n)
		next := map[string]any{}
		if data, err := os.ReadFile(state); err == nil {
			if string(data) == "done" {
				continue
			}
			json.Unmarshal(data, &next)
		}
		for pages, failed := 0, 0; kept < *most; pages++ {
			q := url.Values{"action": {"query"}, "format": {"json"}, "maxlag": {"5"}, "generator": {"categorymembers"}, "gcmtitle": {category},
				"gcmtype": {"file"}, "gcmlimit": {"50"}, "prop": {"imageinfo"}, "iiprop": {"url|mime|size|extmetadata"},
				"iiextmetadatafilter": {"LicenseShortName|Artist|ImageDescription|DateTimeOriginal|Categories|Restrictions"}, "iiextmetadatalanguage": {"en"}}
			for k, v := range next {
				q.Set(k, fmt.Sprint(v))
			}
			req, _ := http.NewRequest("GET", "https://commons.wikimedia.org/w/api.php?"+q.Encode(), nil)
			req.Header.Set("User-Agent", "FlowsearchImages/1.0 (https://flowsearch.org/bots)")
			var a answer
			resp, err := web.Do(req)
			wait := 0
			if err == nil {
				wait, _ = strconv.Atoi(resp.Header.Get("Retry-After"))
				if resp.StatusCode != 200 {
					err = fmt.Errorf("Commons answered %d", resp.StatusCode)
				} else {
					err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&a)
				}
				resp.Body.Close()
			}
			if err == nil && a.Error != nil {
				err = fmt.Errorf("%s: %s", a.Error.Code, a.Error.Info)
			}
			if err != nil {
				failed++
				if failed > 20 {
					log.Fatal("giving up: ", err)
				}
				log.Println(err)
				time.Sleep(time.Duration(max(wait, 10*failed)) * time.Second) // the server asks us to slow down
				continue
			}
			failed = 0
			for _, p := range a.Query.Pages {
				if len(p.Info) == 0 || kept >= *most {
					continue
				}
				i := p.Info[0]
				license := plain(i.Meta["LicenseShortName"], 60)
				free := strings.EqualFold(license, "Public domain") || strings.HasPrefix(license, "CC0")
				if i.Mime != "image/jpeg" || i.Width < 640 || !free || plain(i.Meta["Restrictions"], 60) != "" || seen[i.Page] {
					continue
				}
				name := strings.TrimPrefix(p.Title, "File:")
				title := strings.TrimSuffix(strings.TrimSuffix(name, ".jpg"), ".JPG")
				text, cats := plain(i.Meta["ImageDescription"], 600), plain(i.Meta["Categories"], 600)
				if unfit.MatchString(title + " " + text + " " + strings.ReplaceAll(cats, "|", " ")) {
					continue
				}
				credit := plain(i.Meta["Artist"], 120)
				if credit == "" {
					credit = "unknown author"
				}
				line, _ := json.Marshal(map[string]any{"title": title, "url": i.Page, "text": title + ". " + text + " " + strings.ReplaceAll(cats, "|", ", "), "lang": "en",
					"meta": map[string]string{"file": name, "credit": credit, "license": license, "date": plain(i.Meta["DateTimeOriginal"], 20)}})
				if _, err := file.Write(append(line, '\n')); err != nil {
					log.Fatal(err)
				}
				seen[i.Page] = true
				kept++
			}
			if pages%100 == 0 {
				log.Printf("%s: %d requests, %d pictures kept in all", category, pages, kept)
			}
			if a.Continue == nil {
				os.WriteFile(state, []byte("done"), 0o644)
				break
			}
			next = a.Continue
			data, _ := json.Marshal(next)
			os.WriteFile(state, data, 0o644)
			time.Sleep(200 * time.Millisecond)
		}
	}
	log.Printf("done: %d pictures", kept)
}
