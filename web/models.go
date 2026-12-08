package main

// Community 3D models, edited like a wiki (the earth at earth.flowsearch.org shows and edits them through this API).
//
//   * A model is a .glb file that someone made from their own drone pictures (or other photos). The file is checked on upload, stored in
//     <data>/models/<id>.glb, and never changed afterwards; a better file is uploaded as a new model.
//   * Everything about a model (title, description, tags, place, heading, scale...) is a "revision" in <data>/models/<id>.json. Every edit adds
//     a revision (who, when, what, a summary); nothing is overwritten. An undo adds a new revision that copies an older one.
//   * Writing needs an API key of an account (/account): header X-API-Key or Authorization: Bearer. Reading is open to everyone.
//   * Models go live at once, with no approval. The safety nets: size and shape checks, a limit of uploads and edits per account, a lock when
//     one model is changed too often in a day (an edit war), and three different reports hide a model until it is checked.
//   * Every model is published under CC BY 4.0 (credit the maker; anyone may use, change and share it, even commercially). Only the owner may delete a model.
//
//   POST   /api/v1/models/uploads ...      upload in pieces straight to disk (see modelupload.go): start, PUT pieces, finish
//   GET    /api/v1/models?bbox=w,s,e,n     the live models in a rectangle
//   GET    /api/v1/models/<id>             the model with its whole history
//   GET    /api/v1/models/<id>/file        the .glb
//   POST   /api/v1/models/<id>/edit        {"base_rev":n,"summary":"...","fields":{...}}
//   POST   /api/v1/models/<id>/undo        {"rev":n,"summary":"..."}
//   POST   /api/v1/models/<id>/report      {"reason":"..."}
//   DELETE /api/v1/models/<id>             the owner removes the model

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var modelsDir = fsData + "/models"

const (
	modelEditsPerHour  = 30
	modelWarEdits      = 10 // more edits than this in 24 hours lock the model for the rest of the day
	modelReportsHide   = 3
)

var modelLicences = map[string]bool{"CC-BY-4.0": true} // every model is CC BY 4.0: anyone may use it, even commercially, if they credit the maker

type modelFields struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Lon         float64  `json:"lon"`
	Lat         float64  `json:"lat"`
	Alt         float64  `json:"alt"`     // metres above sea level of the model's origin
	Heading     float64  `json:"heading"` // degrees, clockwise from north
	Scale       float64  `json:"scale"`
	Date        string   `json:"date"` // when the pictures were taken (free text, e.g. 2026-09-14)
	Tool        string   `json:"tool"`
	Drone       string   `json:"drone"`   // the drone or camera that took the pictures (read from the pictures' EXIF by the upload page, or typed)
	Sources     string   `json:"sources"` // where the pictures came from, with their licences
	Creator     string   `json:"creator"` // the name shown as credit
	Licence     string   `json:"licence"`
}

type modelRev struct {
	Rev     int         `json:"rev"`
	T       int64       `json:"t"`
	By      string      `json:"by"`
	Op      string      `json:"op"` // create, edit, undo
	Summary string      `json:"summary"`
	UndoOf  int         `json:"undo_of,omitempty"`
	Fields  modelFields `json:"fields"`
}

type modelDoc struct {
	ID      string         `json:"id"`
	Owner   string         `json:"owner"`
	Size    int64          `json:"size"`
	SHA     string         `json:"sha256"`
	Created int64          `json:"created"`
	Status  string         `json:"status"` // live, hidden, removed
	Reports []modelReport  `json:"reports,omitempty"`
	Revs    []modelRev     `json:"revs"`
	Locked  int64          `json:"locked_until,omitempty"`
	Privacy map[string]any `json:"privacy,omitempty"` // what was done to the pictures in the file on upload
	Error   string         `json:"error,omitempty"`   // why a model failed its checks (status "failed")
	Stage   string         `json:"stage,omitempty"`   // while "processing": what is happening now (for models made from photos, see makemodel.go)
}

type modelReport struct {
	T      int64  `json:"t"`
	Who    string `json:"who"` // a hash of the address, never the address
	Reason string `json:"reason"`
}

var (
	mdMu   sync.Mutex
	mdAll  = map[string]*modelDoc{}
	mdLoad bool
)

func mdLoadAll() {
	if mdLoad {
		return
	}
	mdLoad = true
	files, _ := filepath.Glob(filepath.Join(modelsDir, "m_*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var d modelDoc
		if json.Unmarshal(b, &d) == nil && d.ID != "" && len(d.Revs) > 0 {
			if d.Status == "processing" { // the server stopped while it was checking this model: it was never published
				d.Status, d.Error = "failed", "the server restarted while the model was being checked; please upload it again"
				os.RemoveAll(filepath.Join(modelsDir, d.ID+".work"))
				mdSave(&d)
			}
			mdAll[d.ID] = &d
		}
	}
}

func mdSave(d *modelDoc) error {
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(d, "", " ")
	p := filepath.Join(modelsDir, d.ID+".json")
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func (d *modelDoc) cur() modelRev { return d.Revs[len(d.Revs)-1] }

func modelsCORS(w http.ResponseWriter, r *http.Request) bool {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization")
	h.Set("Access-Control-Max-Age", "86400")
	if r.Method == http.MethodOptions {
		w.WriteHeader(204)
		return false
	}
	return true
}

// modelUser: the account name behind the request's API key
func modelUser(r *http.Request) (string, bool) {
	k := apiKeyOf(r)
	if strings.HasPrefix(k, "ea1.") { // a login token of an earth account
		return earthTokenUser(k)
	}
	id, ok := apiKeyLookup(k)
	if !ok {
		return "", false
	}
	list, err := acctKeysLoad()
	if err != nil {
		return "", false
	}
	for _, k := range list {
		if k.ID == id && !k.Revoked {
			return k.User, true
		}
	}
	return "", false
}

var ctrlRe = regexp.MustCompile(`[\x00-\x08\x0b\x0c\x0e-\x1f]`)

func clean(s string, max int) string {
	s = ctrlRe.ReplaceAllString(strings.TrimSpace(s), "")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// checkFields makes the fields tidy and says what is wrong (nil if fine)
func checkFields(f *modelFields) error {
	f.Title, f.Description, f.Date, f.Tool, f.Sources, f.Creator = clean(f.Title, 120), clean(f.Description, 2000), clean(f.Date, 40), clean(f.Tool, 80), clean(f.Sources, 500), clean(f.Creator, 60)
	f.Drone = clean(f.Drone, 80)
	for _, p := range []*string{&f.Description, &f.Date, &f.Tool, &f.Sources, &f.Drone} { // the words "null" and "undefined" are what a broken page sends for "nothing"
		if *p == "null" || *p == "undefined" {
			*p = ""
		}
	}
	if utf8.RuneCountInString(f.Title) < 3 {
		return fmt.Errorf("the title needs at least 3 characters")
	}
	if adultText(f.Title) || adultText(f.Description) {
		return fmt.Errorf("the title or description is not allowed")
	}
	if f.Tags == nil {
		f.Tags = []string{}
	}
	if len(f.Tags) > 10 {
		f.Tags = f.Tags[:10]
	}
	for i := range f.Tags {
		f.Tags[i] = strings.ToLower(clean(f.Tags[i], 30))
	}
	if math.IsNaN(f.Lon+f.Lat+f.Alt+f.Heading+f.Scale) || f.Lon < -180 || f.Lon > 180 || f.Lat < -85 || f.Lat > 85 {
		return fmt.Errorf("the place is not valid")
	}
	if f.Alt < -500 || f.Alt > 9000 {
		return fmt.Errorf("the height must be between -500 and 9000 metres")
	}
	f.Heading = math.Mod(math.Mod(f.Heading, 360)+360, 360)
	if f.Scale == 0 {
		f.Scale = 1
	}
	if f.Scale < 0.05 || f.Scale > 50 {
		return fmt.Errorf("the scale must be between 0.05 and 50")
	}
	return nil
}

type modelSummary struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Lon     float64  `json:"lon"`
	Lat     float64  `json:"lat"`
	Alt     float64  `json:"alt"`
	Heading float64  `json:"heading"`
	Scale   float64  `json:"scale"`
	Licence string   `json:"licence"`
	Creator string   `json:"creator"`
	Size    int64    `json:"size"`
	Rev     int      `json:"rev"`
	Tags    []string `json:"tags"`
}

func summary(d *modelDoc) modelSummary {
	c := d.cur().Fields
	return modelSummary{d.ID, c.Title, c.Lon, c.Lat, c.Alt, c.Heading, c.Scale, c.Licence, c.Creator, d.Size, d.cur().Rev, c.Tags}
}

func apiModels(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/models"), "/")
	parts := strings.Split(rest, "/")
	if parts[0] == "uploads" { // chunked uploads write straight to disk and must not hold the models lock while data arrives
		modelUploads(w, r, parts)
		return
	}
	mdMu.Lock()
	defer mdMu.Unlock()
	mdLoadAll()
	switch {
	case rest == "" && r.Method == http.MethodGet:
		modelList(w, r)
	case rest == "" && r.Method == http.MethodPost:
		apiErr(w, 410, "gone", "models are now uploaded in pieces: POST /api/v1/models/uploads, PUT the pieces, then POST .../finish")
	case len(parts) == 1 && r.Method == http.MethodGet:
		modelGet(w, r, parts[0])
	case len(parts) == 1 && r.Method == http.MethodDelete:
		modelDelete(w, r, parts[0])
	case len(parts) == 2 && parts[1] == "file" && r.Method == http.MethodGet:
		modelFile(w, r, parts[0])
	case len(parts) == 2 && parts[1] == "edit" && r.Method == http.MethodPost:
		modelEdit(w, r, parts[0], false)
	case len(parts) == 2 && parts[1] == "undo" && r.Method == http.MethodPost:
		modelEdit(w, r, parts[0], true)
	case len(parts) == 2 && parts[1] == "report" && r.Method == http.MethodPost:
		modelReportH(w, r, parts[0])
	default:
		apiErr(w, 404, "not_found", "unknown address")
	}
}

func modelList(w http.ResponseWriter, r *http.Request) {
	var x0, y0, x1, y1 = -180.0, -90.0, 180.0, 90.0
	if s := r.URL.Query().Get("bbox"); s != "" {
		if n, _ := fmt.Sscanf(s, "%f,%f,%f,%f", &x0, &y0, &x1, &y1); n != 4 {
			apiErr(w, 400, "bad_bbox", "bbox=west,south,east,north")
			return
		}
	}
	out := []modelSummary{}
	for _, d := range mdAll {
		c := d.cur().Fields
		if d.Status != "live" || c.Lon < x0 || c.Lon > x1 || c.Lat < y0 || c.Lat > y1 {
			continue
		}
		out = append(out, summary(d))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if len(out) > 500 {
		out = out[:500]
	}
	apiOut(w, r, 0, map[string]any{"models": out})
}

func modelGet(w http.ResponseWriter, r *http.Request, id string) {
	d := mdAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such model")
		return
	}
	apiOut(w, r, 0, map[string]any{"id": d.ID, "status": d.Status, "owner": d.Owner, "size": d.Size, "sha256": d.SHA, "created": d.Created, "locked_until": d.Locked, "reports": len(d.Reports), "current": d.cur(), "history": d.Revs, "privacy": d.Privacy, "problem": d.Error, "stage": d.Stage,
		"credit_text": d.cur().Fields.Creator + " (" + d.cur().Fields.Licence + ")"})
}

func modelFile(w http.ResponseWriter, r *http.Request, id string) {
	d := mdAll[id]
	if d == nil || d.Status != "live" {
		apiErr(w, 404, "not_found", "no such model")
		return
	}
	w.Header().Set("Content-Type", "model/gltf-binary")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, filepath.Join(modelsDir, d.ID+".glb"))
}

var editable = map[string]bool{"title": true, "description": true, "tags": true, "lon": true, "lat": true, "alt": true, "heading": true, "scale": true, "date": true, "tool": true, "drone": true, "sources": true}

func modelEdit(w http.ResponseWriter, r *http.Request, id string, undo bool) {
	user, ok := modelUser(r)
	if !ok {
		apiErr(w, 401, "key_needed", "an API key of an account is needed (get one at /account)")
		return
	}
	d := mdAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such model")
		return
	}
	now := time.Now().Unix()
	if d.Locked > now {
		apiErr(w, 423, "locked", "this model was changed too often today (an edit war); it can be edited again at "+time.Unix(d.Locked, 0).UTC().Format(time.RFC3339)+". Please discuss it first.")
		return
	}
	hour, day := 0, 0
	for _, x := range d.Revs {
		if now-x.T < 86400 {
			day++
		}
	}
	for _, o := range mdAll {
		for _, x := range o.Revs {
			if x.By == user && x.Op != "create" && now-x.T < 3600 {
				hour++
			}
		}
	}
	if hour >= modelEditsPerHour {
		apiErr(w, 429, "too_many", fmt.Sprintf("at most %d edits an hour per account", modelEditsPerHour))
		return
	}
	if day >= modelWarEdits {
		d.Locked = now + 86400
		mdSave(d)
		apiErr(w, 423, "locked", "this model was changed too often today; it is locked for a day")
		return
	}
	var in struct {
		BaseRev int            `json:"base_rev"`
		Rev     int            `json:"rev"`
		Summary string         `json:"summary"`
		Fields  map[string]any `json:"fields"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in) != nil {
		apiErr(w, 400, "bad_json", "the body must be JSON")
		return
	}
	cur := d.cur()
	next := cur.Fields
	op := "edit"
	undoOf := 0
	if undo {
		var src *modelRev
		for i := range d.Revs {
			if d.Revs[i].Rev == in.Rev {
				src = &d.Revs[i]
			}
		}
		if src == nil {
			apiErr(w, 404, "no_rev", "no such revision")
			return
		}
		keepLic, keepCr := next.Licence, next.Creator
		next = src.Fields
		next.Licence, next.Creator = keepLic, keepCr // an undo never changes the licence or the credit
		op, undoOf = "undo", in.Rev
		if in.Summary == "" {
			in.Summary = fmt.Sprintf("undid to revision %d", in.Rev)
		}
	} else {
		if in.BaseRev != cur.Rev {
			w.WriteHeader(409)
			apiOut(w, r, 0, map[string]any{"error": map[string]string{"code": "conflict", "message": "someone changed this model while you were editing; here is their version"}, "current": cur})
			return
		}
		for k := range in.Fields {
			if !editable[k] {
				apiErr(w, 400, "not_editable", "the field "+k+" cannot be edited (only the owner changes the licence and credit, and nobody changes the file)")
				return
			}
		}
		b, _ := json.Marshal(in.Fields)
		if err := json.Unmarshal(b, &next); err != nil {
			apiErr(w, 400, "bad_fields", "a field has the wrong kind of value")
			return
		}
	}
	if err := checkFields(&next); err != nil {
		apiErr(w, 400, "bad_fields", err.Error())
		return
	}
	d.Revs = append(d.Revs, modelRev{Rev: cur.Rev + 1, T: now, By: user, Op: op, Summary: clean(in.Summary, 200), UndoOf: undoOf, Fields: next})
	if err := mdSave(d); err != nil {
		d.Revs = d.Revs[:len(d.Revs)-1]
		apiErr(w, 500, "disk", "could not save")
		return
	}
	apiOut(w, r, 0, map[string]any{"ok": true, "current": d.cur()})
}

func modelReportH(w http.ResponseWriter, r *http.Request, id string) {
	d := mdAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such model")
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in)
	who := acctAddrHash(clientIP(r))
	for _, x := range d.Reports {
		if x.Who == who {
			apiOut(w, r, 0, map[string]any{"ok": true, "note": "you already reported this model"})
			return
		}
	}
	d.Reports = append(d.Reports, modelReport{T: time.Now().Unix(), Who: who, Reason: clean(in.Reason, 200)})
	if len(d.Reports) >= modelReportsHide && d.Status == "live" {
		d.Status = "hidden"
	}
	mdSave(d)
	apiOut(w, r, 0, map[string]any{"ok": true, "hidden": d.Status == "hidden"})
}

func modelDelete(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := modelUser(r)
	if !ok {
		apiErr(w, 401, "key_needed", "an API key of an account is needed")
		return
	}
	d := mdAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such model")
		return
	}
	if d.Owner != user {
		apiErr(w, 403, "not_owner", "only the owner can remove a model")
		return
	}
	d.Status = "removed"
	d.Revs = append(d.Revs, modelRev{Rev: d.cur().Rev + 1, T: time.Now().Unix(), By: user, Op: "edit", Summary: "removed by the owner", Fields: d.cur().Fields})
	os.Remove(filepath.Join(modelsDir, d.ID+".glb"))
	mdSave(d)
	apiOut(w, r, 0, map[string]any{"ok": true})
}

func init() {
	http.HandleFunc("/api/v1/models", apiModels)
	http.HandleFunc("/api/v1/models/", apiModels)
	_ = strconv.Itoa
}
