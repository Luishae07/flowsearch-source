package main

// Flowforum, now a part of the Flowsearch program (it used to be a separate Cloudflare Worker with its own database).
// It lives at /forum on flowsearch.org: communities, posts, comments, votes, reports, pictures (JPEG XL), accounts (a name and a password),
// admins. Everything is kept in /media/data/mysearch/flowforum/ (state.json, the pictures in img/). Every new post or comment is also
// appended to the forum posts file, so it shows in the Forums tab and in /api/v1/forums/search at once, without any reader.
//   api: GET /forum/api/{me,communities,posts,post,export}   POST /forum/api/{signup,login,logout,post,comment,vote,report,delete,community,image,admin/*}
// A POST with JSON must carry the header "x-ff: 1" (a plain cross-site form cannot set it).
// Admins: the names in /media/data/mysearch/flowforum/admins.txt (one a line); nobody becomes an admin through the website.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ffDir = fsData + "/flowforum"

type ffUser struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Hash    string `json:"hash"`
	Salt    string `json:"salt"`
	Banned  bool   `json:"banned"`
	Created int64  `json:"created"`
}
type ffComm struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Title   string `json:"title"`
	Descr   string `json:"descr"`
	Created int64  `json:"created"`
}
type ffPost struct {
	ID      int    `json:"id"`
	Comm    int    `json:"comm"`
	User    int    `json:"user"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Created int64  `json:"created"`
	Score   int    `json:"score"`
	NComm   int    `json:"ncomments"`
	Deleted bool   `json:"deleted"`
	Images  []int  `json:"images,omitempty"`
}
type ffComment struct {
	ID      int    `json:"id"`
	Post    int    `json:"post"`
	User    int    `json:"user"`
	Parent  int    `json:"parent"`
	Body    string `json:"body"`
	Created int64  `json:"created"`
	Score   int    `json:"score"`
	Deleted bool   `json:"deleted"`
}
type ffImage struct {
	ID      int   `json:"id"`
	User    int   `json:"user"`
	Post    int   `json:"post"`
	Size    int   `json:"size"`
	Created int64 `json:"created"`
	Deleted bool  `json:"deleted"`
}
type ffReport struct {
	ID      int    `json:"id"`
	Kind    string `json:"kind"`
	Target  int    `json:"target"`
	User    int    `json:"user"`
	Reason  string `json:"reason"`
	Created int64  `json:"created"`
}
type ffSession struct {
	User    int   `json:"user"`
	Expires int64 `json:"expires"`
}
type ffState struct {
	Users    []ffUser             `json:"users"`
	Comms    []ffComm             `json:"comms"`
	Posts    []ffPost             `json:"posts"`
	Comments []ffComment          `json:"comments"`
	Images   []ffImage            `json:"images"`
	Reports  []ffReport           `json:"reports"`
	Votes    map[string]int       `json:"votes"` // "user|p|id" -> 1 / -1
	Sessions map[string]ffSession `json:"sessions"`
}

var (
	ffMu       sync.Mutex
	ffS        *ffState
	ffNameRe   = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)
	ffCommRe   = regexp.MustCompile(`^[a-zA-Z0-9_]{2,24}$`)
	ffReserved = map[string]bool{"admin": true, "administrator": true, "root": true, "mod": true, "moderator": true, "staff": true, "system": true, "support": true, "flowsearch": true, "flowforum": true, "deleted": true, "null": true, "undefined": true}
	ffSessRe   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func ffLoad() *ffState { // (ffMu held)
	if ffS != nil {
		return ffS
	}
	s := &ffState{Votes: map[string]int{}, Sessions: map[string]ffSession{}}
	if b, err := os.ReadFile(ffDir + "/state.json"); err == nil {
		json.Unmarshal(b, s)
	}
	if s.Votes == nil {
		s.Votes = map[string]int{}
	}
	if s.Sessions == nil {
		s.Sessions = map[string]ffSession{}
	}
	if len(s.Comms) == 0 {
		for i, c := range [][3]string{{"general", "General", "Anything that fits nowhere else."}, {"flowsearch", "Flowsearch", "The search engine: ideas, bugs, sites it should know."},
			{"programming", "Programming", "Code, tools, languages."}, {"python", "Python", "Python and its libraries."}, {"linux", "Linux", "Linux, BSD and free software."},
			{"games", "Games", "Games and game mods."}, {"science", "Science", "Science and space."}} {
			s.Comms = append(s.Comms, ffComm{ID: i + 1, Name: c[0], Title: c[1], Descr: c[2], Created: time.Now().Unix()})
		}
	}
	ffS = s
	return s
}

func ffSave(s *ffState) { // (ffMu held) written to a new file and renamed, so a crash never leaves half a file
	os.MkdirAll(ffDir+"/img", 0o755)
	b, _ := json.Marshal(s)
	tmp := ffDir + "/state.json.tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, ffDir+"/state.json")
	}
}

func ffAdmin(name string) bool {
	b, _ := os.ReadFile(ffDir + "/admins.txt")
	for _, l := range strings.Fields(string(b)) {
		if strings.EqualFold(l, name) {
			return true
		}
	}
	return false
}

// ---- passwords: Argon2id for new and upgraded accounts; the older ones are PBKDF2-HMAC-SHA256, 100,000 rounds ----
func ffPBKDF2(pw, salt []byte) []byte {
	prf := hmac.New(sha256.New, pw)
	prf.Write(salt)
	prf.Write([]byte{0, 0, 0, 1})
	u := prf.Sum(nil)
	t := append([]byte(nil), u...)
	for i := 1; i < 100000; i++ {
		prf.Reset()
		prf.Write(u)
		u = prf.Sum(u[:0])
		for j := range t {
			t[j] ^= u[j]
		}
	}
	return t
}
func ffRand(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
func ffSha(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
// ffHash is what is stored for a password now: Argon2id (see passwordhash.go). Older accounts have the plain PBKDF2 hex string
// and are moved to Argon2id when they next log in.
func ffHash(pw, saltHex string) string {
	salt, _ := hex.DecodeString(saltHex)
	return argonPrefix + hex.EncodeToString(argonHash(pw, salt))
}
func ffMatch(pw, saltHex, stored string) bool {
	if strings.HasPrefix(stored, argonPrefix) {
		return subtle.ConstantTimeCompare([]byte(ffHash(pw, saltHex)), []byte(stored)) == 1
	}
	salt, _ := hex.DecodeString(saltHex)
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(ffPBKDF2([]byte(pw), salt))), []byte(stored)) == 1
}

// ---- small helpers ----
func ffJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func ffFail(w http.ResponseWriter, status int, msg string) {
	ffJSON(w, status, map[string]string{"error": msg})
}

func ffClean(s string, max int) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var b strings.Builder
	for _, r := range s {
		if r < 32 && r != '\n' && r != '\t' {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if rs := []rune(out); len(rs) > max {
		out = string(rs[:max])
	}
	return out
}

type ffMe struct {
	ID   int
	Name string
	Role string
}

func ffCurrent(r *http.Request, s *ffState) *ffMe { // (ffMu held)
	c, err := r.Cookie("ff_session")
	if err != nil || !ffSessRe.MatchString(c.Value) {
		return nil
	}
	se, ok := s.Sessions[ffSha(c.Value)]
	if !ok || se.Expires < time.Now().Unix() || se.User < 1 || se.User > len(s.Users) {
		return nil
	}
	u := s.Users[se.User-1]
	if u.Banned {
		return nil
	}
	role := "user"
	if ffAdmin(u.Name) {
		role = "admin"
	}
	return &ffMe{ID: u.ID, Name: u.Name, Role: role}
}

func ffLogin(w http.ResponseWriter, s *ffState, u ffUser) { // (ffMu held)
	tok := ffRand(32)
	now := time.Now().Unix()
	s.Sessions[ffSha(tok)] = ffSession{User: u.ID, Expires: now + 30*86400}
	for k, v := range s.Sessions {
		if v.Expires < now {
			delete(s.Sessions, k)
		}
	}
	ffSave(s)
	http.SetCookie(w, &http.Cookie{Name: "ff_session", Value: tok, Path: "/forum", MaxAge: 30 * 86400, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	ffJSON(w, 200, map[string]any{"user": map[string]string{"name": u.Name}})
}

func ffUserName(s *ffState, id int) string {
	if id >= 1 && id <= len(s.Users) {
		return s.Users[id-1].Name
	}
	return "deleted"
}

// ---- the feed for the Forums tab: the post in the shape of the posts file, appended on every new post or comment ----
func ffFeedLine(s *ffState, p ffPost) {
	host := "flowsearch.org"
	cm := s.Comms[p.Comm-1]
	type top struct {
		A string `json:"a"`
		T string `json:"t"`
		S int    `json:"s"`
	}
	var cs []ffComment
	for _, c := range s.Comments {
		if c.Post == p.ID && !c.Deleted {
			cs = append(cs, c)
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Score > cs[j].Score })
	var tops []top
	for i, c := range cs {
		if i >= 5 {
			break
		}
		tops = append(tops, top{ffUserName(s, c.User), clip(c.Body, 500), c.Score})
	}
	line, _ := json.Marshal(map[string]any{
		"u": fmt.Sprintf("https://%s/forum/p/%d", host, p.ID), "ap": fmt.Sprintf("https://%s/forum/p/%d", host, p.ID),
		"t": p.Title, "body": clip(p.Body, 1000), "community": "c/" + cm.Name, "name": cm.Title, "instance": host,
		"score": p.Score, "comments": p.NComm, "published": time.Unix(p.Created, 0).UTC().Format(time.RFC3339), "top": tops, "platform": "flowforum",
	})
	if f, err := os.OpenFile(lemmyPostsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		f.Write(append(line, '\n'))
		f.Close()
	}
}

// ---- the API ----
func ffAPI(w http.ResponseWriter, r *http.Request, path string) {
	ffMu.Lock()
	defer ffMu.Unlock()
	s := ffLoad()
	me := ffCurrent(r, s)
	q := r.URL.Query()
	now := time.Now().Unix()

	if r.Method == http.MethodGet {
		switch path {
		case "rules/lists": // the public directory of block / boost lists (rules.go)
			rulesLists(w)
		case "rules/list":
			rulesOne(w, q.Get("id"))
		case "me":
			if me == nil {
				ffJSON(w, 200, map[string]any{"user": nil})
			} else {
				ffJSON(w, 200, map[string]any{"user": map[string]string{"name": me.Name, "role": me.Role}})
			}
		case "communities":
			type row struct {
				Name  string `json:"name"`
				Title string `json:"title"`
				Descr string `json:"descr"`
				Posts int    `json:"posts"`
			}
			cnt := map[int]int{}
			for _, p := range s.Posts {
				if !p.Deleted {
					cnt[p.Comm]++
				}
			}
			var out []row
			for _, c := range s.Comms {
				out = append(out, row{c.Name, c.Title, c.Descr, cnt[c.ID]})
			}
			sort.SliceStable(out, func(i, j int) bool {
				if out[i].Posts != out[j].Posts {
					return out[i].Posts > out[j].Posts
				}
				return out[i].Name < out[j].Name
			})
			ffJSON(w, 200, map[string]any{"communities": out})
		case "posts":
			c := ffClean(q.Get("c"), 24)
			sortBy := q.Get("sort")
			if sortBy != "new" && sortBy != "top" {
				sortBy = "hot"
			}
			page, _ := strconv.Atoi(q.Get("page"))
			page = max(0, min(200, page))
			var list []ffPost
			for _, p := range s.Posts {
				if p.Deleted || (c != "" && !strings.EqualFold(s.Comms[p.Comm-1].Name, c)) {
					continue
				}
				list = append(list, p)
			}
			sort.SliceStable(list, func(i, j int) bool {
				a, b := list[i], list[j]
				switch sortBy {
				case "new":
					return a.Created > b.Created
				case "top":
					if a.Score != b.Score {
						return a.Score > b.Score
					}
					return a.Created > b.Created
				}
				ha := float64(a.Score+1) / (float64(now-a.Created)/3600 + 2)
				hb := float64(b.Score+1) / (float64(now-b.Created)/3600 + 2)
				return ha > hb
			})
			from := min(page*20, len(list))
			to := min(from+21, len(list))
			rows := list[from:to]
			more := len(rows) > 20
			if more {
				rows = rows[:20]
			}
			type pr struct {
				ID        int    `json:"id"`
				Title     string `json:"title"`
				Preview   string `json:"preview"`
				Img       int    `json:"img,omitempty"`
				Created   int64  `json:"created"`
				Score     int    `json:"score"`
				NComments int    `json:"ncomments"`
				Community string `json:"community"`
				Author    string `json:"author"`
			}
			out := []pr{}
			for _, p := range rows {
				img := 0
				if len(p.Images) > 0 {
					img = p.Images[0]
				}
				out = append(out, pr{p.ID, p.Title, clip(p.Body, 300), img, p.Created, p.Score, p.NComm, s.Comms[p.Comm-1].Name, ffUserName(s, p.User)})
			}
			ffJSON(w, 200, map[string]any{"posts": out, "more": more})
		case "post":
			id, _ := strconv.Atoi(q.Get("id"))
			if id < 1 || id > len(s.Posts) || s.Posts[id-1].Deleted {
				ffFail(w, 404, "no such post")
				return
			}
			p := s.Posts[id-1]
			cm := s.Comms[p.Comm-1]
			post := map[string]any{"id": p.ID, "title": p.Title, "body": p.Body, "created": p.Created, "score": p.Score, "ncomments": p.NComm, "community": cm.Name, "community_title": cm.Title, "author": ffUserName(s, p.User)}
			var cs []ffComment
			for _, c := range s.Comments {
				if c.Post == id && !c.Deleted {
					cs = append(cs, c)
				}
			}
			sort.SliceStable(cs, func(i, j int) bool { return cs[i].Score > cs[j].Score })
			if len(cs) > 500 {
				cs = cs[:500]
			}
			cout := []map[string]any{} // an empty list, not null: a post without comments
			for _, c := range cs {
				var par any
				if c.Parent > 0 {
					par = c.Parent
				}
				cout = append(cout, map[string]any{"id": c.ID, "parent_id": par, "body": c.Body, "created": c.Created, "score": c.Score, "author": ffUserName(s, c.User)})
			}
			mine := map[string]int{}
			if me != nil {
				if v, ok := s.Votes[fmt.Sprintf("%d|p|%d", me.ID, id)]; ok {
					mine[fmt.Sprintf("p%d", id)] = v
				}
				for _, c := range cs {
					if v, ok := s.Votes[fmt.Sprintf("%d|c|%d", me.ID, c.ID)]; ok {
						mine[fmt.Sprintf("c%d", c.ID)] = v
					}
				}
			}
			imgs := []int{}
			for _, i := range p.Images {
				if !s.Images[i-1].Deleted {
					imgs = append(imgs, i)
				}
			}
			ffJSON(w, 200, map[string]any{"post": post, "comments": cout, "mine": mine, "images": imgs})
		default:
			ffFail(w, 404, "not found")
		}
		return
	}
	if r.Method != http.MethodPost {
		ffFail(w, 405, "not found")
		return
	}
	if r.Header.Get("x-ff") != "1" {
		ffFail(w, 400, "bad request")
		return
	}

	// a picture: the bytes of a JPEG XL file, at most 3 MB, kept in the data folder
	if path == "image" {
		if me == nil {
			ffFail(w, 401, "Log in first.")
			return
		}
		buf, _ := io.ReadAll(io.LimitReader(r.Body, 3000001))
		if len(buf) < 16 || len(buf) > 3000000 {
			ffFail(w, 400, "A picture is at most 3 MB.")
			return
		}
		if !ffIsJXL(buf) {
			ffFail(w, 400, "Pictures must be JPEG XL files.")
			return
		}
		ffMu.Unlock() // the check asks another server: the forum does not wait for it (s is the one cached state, so it stays right)
		err := ffPictureOK(buf)
		ffMu.Lock()
		if err != nil {
			ffFail(w, 400, err.Error())
			return
		}
		open := 0
		for _, im := range s.Images {
			if im.User == me.ID && im.Post == 0 && !im.Deleted {
				open++
			}
		}
		if open >= 20 {
			ffFail(w, 400, "There are too many pictures that are not in a post yet.")
			return
		}
		id := len(s.Images) + 1
		os.MkdirAll(ffDir+"/img", 0o755)
		if os.WriteFile(fmt.Sprintf("%s/img/%d.jxl", ffDir, id), buf, 0o644) != nil {
			ffFail(w, 500, "The picture could not be saved.")
			return
		}
		s.Images = append(s.Images, ffImage{ID: id, User: me.ID, Size: len(buf), Created: now})
		ffSave(s)
		ffJSON(w, 200, map[string]any{"id": id})
		return
	}

	var body map[string]any
	if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body) != nil {
		ffFail(w, 400, "bad request")
		return
	}
	str := func(k string) string { v, _ := body[k].(string); return v }
	num := func(k string) int {
		switch v := body[k].(type) {
		case float64:
			return int(v)
		case string:
			n, _ := strconv.Atoi(v)
			return n
		}
		return 0
	}

	switch path {
	case "rules/installed": // a counter only; nobody is recorded
		rulesInstalled(w, num("id"))
		return
	case "signup":
		name, pw := str("username"), str("password")
		if !ffNameRe.MatchString(name) {
			ffFail(w, 400, "A username has 3 to 20 letters, digits or underscores.")
			return
		}
		if ffReserved[strings.ToLower(name)] {
			ffFail(w, 400, "That name is reserved.")
			return
		}
		if len(pw) < 8 || len(pw) > 200 {
			ffFail(w, 400, "A password has 8 to 200 characters.")
			return
		}
		for _, u := range s.Users {
			if strings.EqualFold(u.Name, name) {
				ffFail(w, 409, "That name is taken.")
				return
			}
		}
		salt := ffRand(16)
		u := ffUser{ID: len(s.Users) + 1, Name: name, Salt: salt, Hash: ffHash(pw, salt), Created: now}
		s.Users = append(s.Users, u)
		ffLogin(w, s, u)
		return
	case "login":
		name, pw := str("username"), str("password")
		var found *ffUser
		for i := range s.Users {
			if strings.EqualFold(s.Users[i].Name, name) {
				found = &s.Users[i]
			}
		}
		right := false
		if found != nil {
			right = ffMatch(pw, found.Salt, found.Hash)
		} else {
			ffHash(pw, "00000000000000000000000000000000") // about the same time whether the name exists or not
		}
		if found == nil || found.Banned || !right {
			ffFail(w, 401, "Wrong name or password.")
			return
		}
		if !strings.HasPrefix(found.Hash, argonPrefix) {
			found.Hash = ffHash(pw, found.Salt) // an older account moves to Argon2id; ffLogin saves it
		}
		ffLogin(w, s, *found)
		return
	case "logout":
		if c, err := r.Cookie("ff_session"); err == nil {
			delete(s.Sessions, ffSha(c.Value))
			ffSave(s)
		}
		http.SetCookie(w, &http.Cookie{Name: "ff_session", Value: "", Path: "/forum", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
		ffJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	if me == nil {
		ffFail(w, 401, "Log in first.")
		return
	}

	switch path {
	case "account/delete":
		right := false
		for _, u := range s.Users {
			if u.ID == me.ID {
				right = ffMatch(str("password"), u.Salt, u.Hash)
			}
		}
		if !right {
			ffFail(w, 401, "Wrong password. Nothing was deleted.")
			return
		}
		ffDeleteAccount(s, me.ID)
		ffSave(s)
		http.SetCookie(w, &http.Cookie{Name: "ff_session", Value: "", Path: "/forum", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
		ffJSON(w, 200, map[string]bool{"ok": true})
	case "post":
		title, text :=ffClean(str("title"), 300), ffClean(str("body"), 10000)
		cid := 0
		for _, c := range s.Comms {
			if strings.EqualFold(c.Name, ffClean(str("community"), 24)) {
				cid = c.ID
			}
		}
		if cid == 0 {
			ffFail(w, 400, "No such community.")
			return
		}
		if len([]rune(title)) < 3 {
			ffFail(w, 400, "The title needs at least 3 characters.")
			return
		}
		if adultText(title) || adultText(text) {
			ffFail(w, 400, "That post is not allowed here.")
			return
		}
		p := ffPost{ID: len(s.Posts) + 1, Comm: cid, User: me.ID, Title: title, Body: text, Created: now}
		if imgs, ok := body["images"].([]any); ok {
			for _, x := range imgs {
				if f, ok := x.(float64); ok && len(p.Images) < 4 {
					i := int(f)
					if i >= 1 && i <= len(s.Images) && s.Images[i-1].User == me.ID && s.Images[i-1].Post == 0 && !s.Images[i-1].Deleted {
						s.Images[i-1].Post = p.ID
						p.Images = append(p.Images, i)
					}
				}
			}
		}
		s.Posts = append(s.Posts, p)
		ffSave(s)
		ffFeedLine(s, p)
		ffJSON(w, 200, map[string]any{"id": p.ID})
	case "comment":
		text := ffClean(str("body"), 5000)
		pid := num("post_id")
		if text == "" {
			ffFail(w, 400, "The comment is empty.")
			return
		}
		if adultText(text) {
			ffFail(w, 400, "That comment is not allowed here.")
			return
		}
		if pid < 1 || pid > len(s.Posts) || s.Posts[pid-1].Deleted {
			ffFail(w, 404, "No such post.")
			return
		}
		par := num("parent_id")
		if par != 0 && (par < 1 || par > len(s.Comments) || s.Comments[par-1].Post != pid || s.Comments[par-1].Deleted) {
			ffFail(w, 404, "No such comment.")
			return
		}
		c := ffComment{ID: len(s.Comments) + 1, Post: pid, User: me.ID, Parent: par, Body: text, Created: now}
		s.Comments = append(s.Comments, c)
		s.Posts[pid-1].NComm++
		ffSave(s)
		ffFeedLine(s, s.Posts[pid-1])
		ffJSON(w, 200, map[string]any{"id": c.ID})
	case "vote":
		kind := str("kind")
		id := num("id")
		dir := num("dir")
		if (kind != "p" && kind != "c") || id < 1 || dir < -1 || dir > 1 {
			ffFail(w, 400, "bad request")
			return
		}
		key := fmt.Sprintf("%d|%s|%d", me.ID, kind, id)
		old := s.Votes[key]
		if kind == "p" {
			if id > len(s.Posts) || s.Posts[id-1].Deleted {
				ffFail(w, 404, "not found")
				return
			}
			if s.Posts[id-1].User == me.ID {
				ffFail(w, 400, "You cannot vote on your own post.")
				return
			}
			s.Posts[id-1].Score += dir - old
		} else {
			if id > len(s.Comments) || s.Comments[id-1].Deleted {
				ffFail(w, 404, "not found")
				return
			}
			if s.Comments[id-1].User == me.ID {
				ffFail(w, 400, "You cannot vote on your own post.")
				return
			}
			s.Comments[id-1].Score += dir - old
		}
		if dir == 0 {
			delete(s.Votes, key)
		} else {
			s.Votes[key] = dir
		}
		ffSave(s)
		ffJSON(w, 200, map[string]bool{"ok": true})
	case "report":
		kind := "p"
		if str("kind") == "c" {
			kind = "c"
		}
		s.Reports = append(s.Reports, ffReport{ID: len(s.Reports) + 1, Kind: kind, Target: num("id"), User: me.ID, Reason: ffClean(str("reason"), 500), Created: now})
		ffSave(s)
		ffJSON(w, 200, map[string]bool{"ok": true})
	case "delete":
		kind := "p"
		if str("kind") == "c" {
			kind = "c"
		}
		id := num("id")
		if kind == "p" {
			if id < 1 || id > len(s.Posts) {
				ffFail(w, 404, "not found")
				return
			}
			if s.Posts[id-1].User != me.ID && me.Role != "admin" {
				ffFail(w, 403, "Not allowed.")
				return
			}
			s.Posts[id-1].Deleted = true
			s.Posts[id-1].Title, s.Posts[id-1].Body = "", "" // deleted means gone, not hidden
			for _, i := range s.Posts[id-1].Images {
				s.Images[i-1].Deleted = true
				os.Remove(fmt.Sprintf("%s/img/%d.jxl", ffDir, i))
			}
		} else {
			if id < 1 || id > len(s.Comments) {
				ffFail(w, 404, "not found")
				return
			}
			if s.Comments[id-1].User != me.ID && me.Role != "admin" {
				ffFail(w, 403, "Not allowed.")
				return
			}
			s.Comments[id-1].Deleted = true
			s.Comments[id-1].Body = ""
		}
		ffSave(s)
		ffJSON(w, 200, map[string]bool{"ok": true})
	case "community":
		name := str("name")
		if !ffCommRe.MatchString(name) {
			ffFail(w, 400, "A community name has 2 to 24 letters, digits or underscores.")
			return
		}
		if ffReserved[strings.ToLower(name)] {
			ffFail(w, 400, "That name is reserved.")
			return
		}
		for _, c := range s.Comms {
			if strings.EqualFold(c.Name, name) {
				ffFail(w, 409, "That community exists.")
				return
			}
		}
		title := ffClean(str("title"), 60)
		if title == "" {
			title = name
		}
		s.Comms = append(s.Comms, ffComm{ID: len(s.Comms) + 1, Name: name, Title: title, Descr: ffClean(str("descr"), 300), Created: now})
		ffSave(s)
		ffJSON(w, 200, map[string]string{"name": name})
	case "rules/publish":
		rulesPublish(w, me, body)
	case "rules/delete":
		rulesDelete(w, me, num("id"))
	case "admin/reports":
		if me.Role != "admin" {
			ffFail(w, 404, "not found")
			return
		}
		var out []map[string]any
		for i := len(s.Reports) - 1; i >= 0 && len(out) < 100; i-- {
			x := s.Reports[i]
			out = append(out, map[string]any{"id": x.ID, "kind": x.Kind, "target_id": x.Target, "reason": x.Reason, "created": x.Created, "reporter": ffUserName(s, x.User)})
		}
		ffJSON(w, 200, map[string]any{"reports": out})
	case "admin/ban":
		if me.Role != "admin" {
			ffFail(w, 404, "not found")
			return
		}
		name := str("username")
		for i := range s.Users {
			if strings.EqualFold(s.Users[i].Name, name) && !ffAdmin(s.Users[i].Name) {
				s.Users[i].Banned = true
				for k, v := range s.Sessions {
					if v.User == s.Users[i].ID {
						delete(s.Sessions, k)
					}
				}
			}
		}
		ffSave(s)
		ffJSON(w, 200, map[string]bool{"ok": true})
	default:
		ffFail(w, 404, "not found")
	}
}

// JPEG XL: a bare codestream starts FF 0A, a container starts with the 12 bytes 00 00 00 0C 4A 58 4C 20 0D 0A 87 0A
func ffIsJXL(b []byte) bool {
	if len(b) > 1 && b[0] == 0xff && b[1] == 0x0a {
		return true
	}
	sig := []byte{0x00, 0x00, 0x00, 0x0c, 0x4a, 0x58, 0x4c, 0x20, 0x0d, 0x0a, 0x87, 0x0a}
	return len(b) >= 12 && string(b[:12]) == string(sig)
}

var ffImgRe = regexp.MustCompile(`^/forum/img/(\d+)$`)

func ffHandler(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/forum/api/"):
		ffAPI(w, r, strings.TrimPrefix(p, "/forum/api/"))
		return
	case strings.HasPrefix(p, "/forum/jsquash/"): // the JPEG XL encoder that runs in the visitor's browser
		name := filepath.Base(p)
		if name != "jxl_enc.js" && name != "jxl_enc.wasm" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, ffDir+"/jsquash/"+name)
		return
	}
	if m := ffImgRe.FindStringSubmatch(p); m != nil {
		id, _ := strconv.Atoi(m[1])
		ffMu.Lock()
		s := ffLoad()
		ok := id >= 1 && id <= len(s.Images) && !s.Images[id-1].Deleted
		ffMu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jxl")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		http.ServeFile(w, r, fmt.Sprintf("%s/img/%d.jxl", ffDir, id))
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", 405)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	fmt.Fprint(w, shell("Flowforum - Flowsearch", novaWrap("", ffPage, false)))
}

func init() {
	http.HandleFunc("/forum", ffHandler)
	http.HandleFunc("/forum/", ffHandler)
}
