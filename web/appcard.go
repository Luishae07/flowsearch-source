package main

// A card above the search results for an app by name: icon, name, what it is and a screenshot. The apps are listed in
// <data>/appshots/apps.json; the pictures beside it (<id>.jxl taken in the virtual phone, <id>-icon.jxl) are served at /appshot/.

import (
	"encoding/json"
	"html"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type appEntry struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Match []string `json:"match"` // the searches that show the card, lower case
	Desc  string   `json:"desc"`
	URL   string   `json:"url"`
}

var appShotDir = fsData + "/appshots"

var appShotName = regexp.MustCompile(`^[A-Za-z0-9_.]{1,100}(-icon)?\.jxl$`)

// appPic is the address of one picture, with the time it was made so that a new one is not hidden by a cache; "" without a file.
func appPic(name string) string {
	st, err := os.Stat(appShotDir + "/" + name)
	if err != nil {
		return ""
	}
	return "/appshot/" + name + "?v=" + strconv.FormatInt(st.ModTime().Unix(), 10)
}

func appCard(q string) string {
	b, err := os.ReadFile(appShotDir + "/apps.json")
	if err != nil {
		return ""
	}
	var apps []appEntry
	if json.Unmarshal(b, &apps) != nil {
		return ""
	}
	q = strings.Join(strings.Fields(strings.ToLower(q)), " ")
	for _, a := range apps {
		for _, m := range a.Match {
			if q != m {
				continue
			}
			icon, shot := appPic(a.ID+"-icon.jxl"), appPic(a.ID+".jxl")
			out := `<div class=scard style="display:flex;gap:16px;align-items:flex-start;flex-wrap:wrap;padding:16px 18px"><div style="flex:1;min-width:200px">`
			if icon != "" {
				out += `<img src="` + icon + `" alt="" width=64 height=64 style="border-radius:14px">`
			}
			out += `<h2 style="margin:8px 0 6px">` + html.EscapeString(a.Name) + `</h2><p>` + html.EscapeString(a.Desc) + `</p><p><a href="` + html.EscapeString(a.URL) + `">Get the app</a></p></div>`
			if shot != "" {
				out += `<img src="` + shot + `" alt="Screenshot of ` + html.EscapeString(a.Name) + `" width=180 height=400 loading=lazy style="border-radius:16px;margin:0 auto">`
			}
			return out + `</div>`
		}
	}
	return ""
}

func init() {
	http.HandleFunc("/appshot/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/appshot/")
		if !appShotName.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jxl")
		http.ServeFile(w, r, appShotDir+"/"+name)
	})
}
