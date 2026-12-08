package main

// Rules: lists of websites a person blocks (never wants in results) or boosts (wants first). The lists a person uses live in the browser
// (localStorage "fs_rules") and are applied there, so what someone blocks never reaches the server. This file is the public directory of shared lists:
// a Flowforum account can publish a list, anybody can install one (an install is only a counter that goes up; nobody is recorded).
//   GET  /forum/api/rules/lists          the lists (without their entries), most installed first
//   GET  /forum/api/rules/list?id=N      one list with its entries
//   POST /forum/api/rules/installed {id} the install counter of a list goes up by one
//   POST /forum/api/rules/publish        {name, descr, block:[], boost:[]}   (logged in)
//   POST /forum/api/rules/delete {id}    the author or an admin
// The page is /rules (rulespage.go); the script that applies the rules on the results page is rulesJS.

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type ruleList struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Descr    string   `json:"descr"`
	Author   string   `json:"author"`
	Created  int64    `json:"created"`
	Block    []string `json:"block"`
	Boost    []string `json:"boost"`
	Installs int      `json:"installs"`
}

var (
	rulesMu    sync.Mutex
	rulesData  []ruleList
	rulesLoad  bool
	rulesFile  = fsData + "/rules/lists.json"
	ruleHostRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)
)

func rulesInit() { // (rulesMu held)
	if rulesLoad {
		return
	}
	rulesLoad = true
	if b, err := os.ReadFile(rulesFile); err == nil {
		json.Unmarshal(b, &rulesData)
	}
}

func rulesSave() { // (rulesMu held)
	os.MkdirAll(fsData+"/rules", 0o755)
	b, _ := json.Marshal(rulesData)
	tmp := rulesFile + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, rulesFile)
	}
}

// ruleHosts cleans a list of host names: lower case, no www., only valid names, no duplicates, at most 3,000.
func ruleHosts(v any) []string {
	arr, _ := v.([]any)
	seen := map[string]bool{}
	out := []string{}
	for _, x := range arr {
		s, _ := x.(string)
		s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "www.")
		s = strings.TrimSuffix(s, "/")
		if strings.Contains(s, "/") || !ruleHostRe.MatchString(s) || !strings.Contains(s, ".") || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
		if len(out) >= 3000 {
			break
		}
	}
	return out
}

func rulesLists(w http.ResponseWriter) {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	rulesInit()
	type row struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Descr    string `json:"descr"`
		Author   string `json:"author"`
		Created  int64  `json:"created"`
		Blocks   int    `json:"blocks"`
		Boosts   int    `json:"boosts"`
		Installs int    `json:"installs"`
	}
	out := []row{}
	for _, l := range rulesData {
		out = append(out, row{l.ID, l.Name, l.Descr, l.Author, l.Created, len(l.Block), len(l.Boost), l.Installs})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Installs > out[j].Installs })
	ffJSON(w, 200, map[string]any{"lists": out})
}

func rulesOne(w http.ResponseWriter, id string) {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	rulesInit()
	for _, l := range rulesData {
		if itoa(l.ID) == id {
			ffJSON(w, 200, l)
			return
		}
	}
	ffFail(w, 404, "no such list")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

func rulesInstalled(w http.ResponseWriter, id int) {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	rulesInit()
	for i := range rulesData {
		if rulesData[i].ID == id {
			rulesData[i].Installs++
			rulesSave()
			break
		}
	}
	ffJSON(w, 200, map[string]bool{"ok": true})
}

func rulesPublish(w http.ResponseWriter, me *ffMe, body map[string]any) {
	name := ffClean(strFrom(body["name"]), 60)
	descr := ffClean(strFrom(body["descr"]), 300)
	block, boost := ruleHosts(body["block"]), ruleHosts(body["boost"])
	if len([]rune(name)) < 3 {
		ffFail(w, 400, "The name needs at least 3 characters.")
		return
	}
	if len(block)+len(boost) < 1 {
		ffFail(w, 400, "The list is empty. Add at least one website.")
		return
	}
	if adultText(name) || adultText(descr) {
		ffFail(w, 400, "That name is not allowed here.")
		return
	}
	rulesMu.Lock()
	defer rulesMu.Unlock()
	rulesInit()
	mine, now := 0, time.Now().Unix()
	for _, l := range rulesData {
		if l.Author == me.Name {
			mine++
			if strings.EqualFold(l.Name, name) {
				ffFail(w, 409, "You already have a list with that name.")
				return
			}
			if now-l.Created < 60 {
				ffFail(w, 429, "Wait a minute before publishing another list.")
				return
			}
		}
	}
	if mine >= 10 {
		ffFail(w, 400, "An account can publish up to 10 lists.")
		return
	}
	l := ruleList{ID: nextRuleID(), Name: name, Descr: descr, Author: me.Name, Created: now, Block: block, Boost: boost}
	rulesData = append(rulesData, l)
	rulesSave()
	ffJSON(w, 200, map[string]any{"id": l.ID})
}

func nextRuleID() int {
	m := 0
	for _, l := range rulesData {
		if l.ID > m {
			m = l.ID
		}
	}
	return m + 1
}

func rulesDelete(w http.ResponseWriter, me *ffMe, id int) {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	rulesInit()
	for i, l := range rulesData {
		if l.ID == id {
			if l.Author != me.Name && me.Role != "admin" {
				ffFail(w, 403, "Not allowed.")
				return
			}
			rulesData = append(rulesData[:i], rulesData[i+1:]...)
			rulesSave()
			ffJSON(w, 200, map[string]bool{"ok": true})
			return
		}
	}
	ffFail(w, 404, "not found")
}

func strFrom(v any) string { s, _ := v.(string); return s }
