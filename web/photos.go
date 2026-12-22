package main

// Community photos on the earth, edited like a wiki (earth.flowsearch.org/photos). A photo is one JPEG with a place on the map.
//
//   * The browser shrinks the photo to at most 2048 pixels (which also removes its hidden EXIF data) and sends it with ONE request; the server writes the bytes
//     straight to disk (never into memory), cuts out any hidden data that is left, blurs faces and number plates (blur.py, the same as for 3D models),
//     and only then publishes it. A photo that cannot be checked is never published.
//   * Everything about a photo (title, description, tags, place, direction, date) is a revision in <data>/photos/<id>.json. Every edit adds a revision; an undo
//     adds a revision that copies an older one. Nothing is overwritten.
//   * Every photo is published under CC BY 4.0. Photos go live at once, with no approval; three different reports hide one until it is checked.
//
//   POST   /api/v1/photos?meta={json}      body = the JPEG; header/param rights=yes   -> 202 {"id":"p_..."}   (checked in the background)
//   GET    /api/v1/photos?bbox=w,s,e,n     the live photos in a rectangle
//   GET    /api/v1/photos/<id>             the photo with its whole history
//   GET    /api/v1/photos/<id>/file        the JPEG
//   POST   /api/v1/photos/<id>/edit        {"base_rev":n,"summary":"...","fields":{...}}
//   POST   /api/v1/photos/<id>/undo        {"rev":n,"summary":"..."}
//   POST   /api/v1/photos/<id>/report      {"reason":"..."}
//   DELETE /api/v1/photos/<id>             the owner removes the photo

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var photosDir = fsData + "/photos"

const (
	photoMaxBytes   = 12 << 20
	photoMaxSide    = 2048
	photoMinSide    = 200
	photoEditsHour  = 30
	photoReportHide = 3
)

type photoFields struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Lon         float64  `json:"lon"`
	Lat         float64  `json:"lat"`
	Heading     float64  `json:"heading"` // the direction the camera looked, degrees clockwise from north; -1 = not known
	Date        string   `json:"date"`
	Creator     string   `json:"creator"`
	Licence     string   `json:"licence"`
}

type photoRev struct {
	Rev     int         `json:"rev"`
	T       int64       `json:"t"`
	By      string      `json:"by"`
	Op      string      `json:"op"` // create, edit, undo
	Summary string      `json:"summary"`
	UndoOf  int         `json:"undo_of,omitempty"`
	Fields  photoFields `json:"fields"`
}

type photoDoc struct {
	ID      string         `json:"id"`
	Owner   string         `json:"owner"`
	Size    int64          `json:"size"`
	W       int            `json:"w"`
	H       int            `json:"h"`
	SHA     string         `json:"sha256"`
	Created int64          `json:"created"`
	Status  string         `json:"status"` // processing, live, hidden, removed, failed
	Reports []modelReport  `json:"reports,omitempty"`
	Revs    []photoRev     `json:"revs"`
	Privacy map[string]any `json:"privacy,omitempty"`
	Error   string         `json:"error,omitempty"`
}

func (d *photoDoc) cur() photoRev { return d.Revs[len(d.Revs)-1] }

var (
	phMu   sync.Mutex
	phAll  = map[string]*photoDoc{}
	phLoad bool
)

func phLoadAll() {
	if phLoad {
		return
	}
	phLoad = true
	files, _ := filepath.Glob(filepath.Join(photosDir, "p_*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var d photoDoc
		if json.Unmarshal(b, &d) == nil && d.ID != "" && len(d.Revs) > 0 {
			if d.Status == "processing" { // the server stopped while it was checking this photo: it was never published
				d.Status, d.Error = "failed", "the server restarted while the photo was being checked; please upload it again"
				phSave(&d)
			}
			phAll[d.ID] = &d
		}
	}
	// leftovers of checks that never finished
	old, _ := filepath.Glob(filepath.Join(photosDir, "p_*.work"))
	for _, w := range old {
		os.RemoveAll(w)
	}
}

func phSave(d *photoDoc) error {
	if err := os.MkdirAll(photosDir, 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(d, "", " ")
	p := filepath.Join(photosDir, d.ID+".json")
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func checkPhotoFields(f *photoFields) error {
	f.Title, f.Description, f.Date, f.Creator = clean(f.Title, 120), clean(f.Description, 2000), clean(f.Date, 40), clean(f.Creator, 60)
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
	if math.IsNaN(f.Lon+f.Lat+f.Heading) || f.Lon < -180 || f.Lon > 180 || f.Lat < -85 || f.Lat > 85 {
		return fmt.Errorf("the place is not valid")
	}
	if f.Heading < 0 || f.Heading >= 360 {
		if f.Heading != -1 {
			f.Heading = math.Mod(math.Mod(f.Heading, 360)+360, 360)
		}
	}
	f.Licence = "CC-BY-4.0"
	return nil
}

type photoSummary struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Lon     float64  `json:"lon"`
	Lat     float64  `json:"lat"`
	Heading float64  `json:"heading"`
	Creator string   `json:"creator"`
	Date    string   `json:"date"`
	W       int      `json:"w"`
	H       int      `json:"h"`
	Rev     int      `json:"rev"`
	Tags    []string `json:"tags"`
	Owner   string   `json:"owner"`
}

func phSummary(d *photoDoc) photoSummary {
	c := d.cur().Fields
	return photoSummary{d.ID, c.Title, c.Lon, c.Lat, c.Heading, c.Creator, c.Date, d.W, d.H, d.cur().Rev, c.Tags, d.Owner}
}

func apiPhotos(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/photos"), "/")
	parts := strings.Split(rest, "/")
	if rest == "" && r.Method == http.MethodPost { // the body (up to 12 MB) is copied to disk before the lock is taken
		photoUpload(w, r)
		return
	}
	phMu.Lock()
	defer phMu.Unlock()
	phLoadAll()
	switch {
	case rest == "" && r.Method == http.MethodGet:
		photoList(w, r)
	case len(parts) == 1 && r.Method == http.MethodGet:
		photoGet(w, r, parts[0])
	case len(parts) == 1 && r.Method == http.MethodDelete:
		photoDelete(w, r, parts[0])
	case len(parts) == 2 && parts[1] == "file" && r.Method == http.MethodGet:
		photoFile(w, r, parts[0])
	case len(parts) == 2 && parts[1] == "edit" && r.Method == http.MethodPost:
		photoEdit(w, r, parts[0], false)
	case len(parts) == 2 && parts[1] == "undo" && r.Method == http.MethodPost:
		photoEdit(w, r, parts[0], true)
	case len(parts) == 2 && parts[1] == "report" && r.Method == http.MethodPost:
		photoReport(w, r, parts[0])
	default:
		apiErr(w, 404, "not_found", "unknown address")
	}
}

func photoUpload(w http.ResponseWriter, r *http.Request) {
	user, ok := modelUser(r)
	if !ok {
		apiErr(w, 401, "key_needed", "please log in first")
		return
	}
	q := r.URL.Query()
	if q.Get("rights") != "yes" {
		apiErr(w, 400, "rights", "please confirm that you took the photo (or may share it) under CC BY 4.0")
		return
	}
	var f photoFields
	if json.Unmarshal([]byte(q.Get("meta")), &f) != nil {
		apiErr(w, 400, "bad_meta", "meta must be JSON: {\"title\":...,\"lon\":...,\"lat\":...}")
		return
	}
	if f.Creator == "" {
		f.Creator = user
	}
	if err := checkPhotoFields(&f); err != nil {
		apiErr(w, 400, "bad_fields", err.Error())
		return
	}
	if r.ContentLength > photoMaxBytes {
		apiErr(w, 413, "too_big", "a photo can be at most 12 MB (the upload page shrinks it for you)")
		return
	}
	if freeBytes(photosDirOrParent()) < 2<<30 {
		apiErr(w, 507, "disk_full", "the server is nearly out of space; please try again later")
		return
	}
	phMu.Lock()
	phLoadAll()
	phMu.Unlock()
	var rb [4]byte
	rand.Read(rb[:])
	id := "p_" + hex.EncodeToString(rb[:])
	work := filepath.Join(photosDir, id+".work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		apiErr(w, 500, "disk", "could not store the photo")
		return
	}
	raw, err := os.Create(filepath.Join(work, "raw"))
	if err != nil {
		os.RemoveAll(work)
		apiErr(w, 500, "disk", "could not store the photo")
		return
	}
	n, err := io.Copy(raw, io.LimitReader(r.Body, photoMaxBytes+1))
	raw.Close()
	if err != nil || n == 0 || n > photoMaxBytes {
		os.RemoveAll(work)
		apiErr(w, 400, "bad_body", "send the JPEG as the request body (at most 12 MB)")
		return
	}
	now := time.Now().Unix()
	d := &photoDoc{ID: id, Owner: user, Created: now, Status: "processing", Revs: []photoRev{{Rev: 1, T: now, By: user, Op: "create", Summary: "uploaded", Fields: f}}}
	phMu.Lock()
	phAll[id] = d
	phSave(d)
	phMu.Unlock()
	go photoProcess(id)
	w.WriteHeader(202)
	apiOut(w, r, 0, map[string]any{"id": id, "status": "processing"})
}

func photosDirOrParent() string {
	os.MkdirAll(photosDir, 0o755)
	return photosDir
}

func photoFail(id, why string) {
	phMu.Lock()
	defer phMu.Unlock()
	if d := phAll[id]; d != nil {
		d.Status, d.Error = "failed", why
		phSave(d)
	}
	os.RemoveAll(filepath.Join(photosDir, id+".work"))
}

// photoProcess checks one photo from disk: a real JPEG of a sane size, hidden data cut out, faces and plates blurred.
func photoProcess(id string) {
	procMu.Lock()
	defer procMu.Unlock()
	work := filepath.Join(photosDir, id+".work")
	in, err := os.Open(filepath.Join(work, "raw"))
	if err != nil {
		photoFail(id, "the photo was lost")
		return
	}
	clean1, err := os.Create(filepath.Join(work, "0.jpg"))
	if err != nil {
		in.Close()
		photoFail(id, "could not store the photo")
		return
	}
	err = stripJPEG(in, clean1)
	in.Close()
	clean1.Close()
	os.Remove(filepath.Join(work, "raw"))
	if err != nil {
		photoFail(id, "this is not a valid JPEG photo ("+err.Error()+")")
		return
	}
	fh, err := os.Open(filepath.Join(work, "0.jpg"))
	if err != nil {
		photoFail(id, "could not read the photo")
		return
	}
	cfg, format, err := image.DecodeConfig(fh)
	fh.Close()
	if err != nil || format != "jpeg" {
		photoFail(id, "this is not a valid JPEG photo")
		return
	}
	if cfg.Width > photoMaxSide || cfg.Height > photoMaxSide {
		photoFail(id, "the photo is larger than 2048 pixels; the upload page shrinks photos in your browser, please use it")
		return
	}
	if cfg.Width < photoMinSide || cfg.Height < photoMinSide {
		photoFail(id, "the photo is too small (at least 200 pixels on each side)")
		return
	}
	faces, plates, det, err := runBlur(work)
	if err != nil {
		photoFail(id, err.Error())
		return
	}
	if err := jevPicturesOK([]string{filepath.Join(work, "0.jpg")}); err != nil {
		photoFail(id, err.Error())
		return
	}
	h := sha256.New()
	fh, err = os.Open(filepath.Join(work, "0.jpg"))
	if err != nil {
		photoFail(id, "could not read the photo")
		return
	}
	size, _ := io.Copy(h, fh)
	fh.Close()
	sum := hex.EncodeToString(h.Sum(nil))
	phMu.Lock()
	defer phMu.Unlock()
	d := phAll[id]
	if d == nil {
		os.RemoveAll(work)
		return
	}
	for _, o := range phAll {
		if o != d && o.SHA == sum && (o.Status == "live" || o.Status == "hidden") {
			d.Status, d.Error = "failed", "this photo has already been uploaded ("+o.ID+")"
			phSave(d)
			os.RemoveAll(work)
			return
		}
	}
	if err := os.Rename(filepath.Join(work, "0.jpg"), filepath.Join(photosDir, id+".jpg")); err != nil {
		d.Status, d.Error = "failed", "could not store the photo"
		phSave(d)
		os.RemoveAll(work)
		return
	}
	os.RemoveAll(work)
	d.Size, d.W, d.H, d.SHA, d.Status = size, cfg.Width, cfg.Height, sum, "live"
	d.Privacy = map[string]any{"metadata_removed": true, "faces_blurred": faces, "plates_blurred": plates, "detectors": det}
	phSave(d)
}

func photoList(w http.ResponseWriter, r *http.Request) {
	x0, y0, x1, y1 := -180.0, -90.0, 180.0, 90.0
	if s := r.URL.Query().Get("bbox"); s != "" {
		if n, _ := fmt.Sscanf(s, "%f,%f,%f,%f", &x0, &y0, &x1, &y1); n != 4 {
			apiErr(w, 400, "bad_bbox", "bbox=west,south,east,north")
			return
		}
	}
	out := []photoSummary{}
	for _, d := range phAll {
		c := d.cur().Fields
		if d.Status != "live" || c.Lon < x0 || c.Lon > x1 || c.Lat < y0 || c.Lat > y1 {
			continue
		}
		out = append(out, phSummary(d))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if len(out) > 1000 {
		out = out[:1000]
	}
	apiOut(w, r, 0, map[string]any{"photos": out})
}

func photoGet(w http.ResponseWriter, r *http.Request, id string) {
	d := phAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such photo")
		return
	}
	apiOut(w, r, 0, map[string]any{"id": d.ID, "status": d.Status, "owner": d.Owner, "size": d.Size, "w": d.W, "h": d.H, "sha256": d.SHA, "created": d.Created,
		"reports": len(d.Reports), "current": d.cur(), "history": d.Revs, "privacy": d.Privacy, "problem": d.Error,
		"credit_text": d.cur().Fields.Creator + " (CC-BY-4.0)"})
}

func photoFile(w http.ResponseWriter, r *http.Request, id string) {
	d := phAll[id]
	if d == nil || d.Status != "live" {
		apiErr(w, 404, "not_found", "no such photo")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, filepath.Join(photosDir, d.ID+".jpg"))
}

var photoEditable = map[string]bool{"title": true, "description": true, "tags": true, "lon": true, "lat": true, "heading": true, "date": true}

func photoEdit(w http.ResponseWriter, r *http.Request, id string, undo bool) {
	user, ok := modelUser(r)
	if !ok {
		apiErr(w, 401, "key_needed", "please log in first")
		return
	}
	d := phAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such photo")
		return
	}
	var in struct {
		BaseRev int             `json:"base_rev"`
		Rev     int             `json:"rev"`
		Summary string          `json:"summary"`
		Fields  json.RawMessage `json:"fields"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in) != nil {
		apiErr(w, 400, "bad_json", "send JSON")
		return
	}
	// edits per hour per account
	cut, cnt := time.Now().Add(-time.Hour).Unix(), 0
	for _, o := range phAll {
		for _, rv := range o.Revs {
			if rv.By == user && rv.T > cut && rv.Op != "create" {
				cnt++
			}
		}
	}
	if cnt >= photoEditsHour {
		apiErr(w, 429, "edit_limit", "too many edits this hour; please wait")
		return
	}
	cur := d.cur()
	nf := cur.Fields
	rev := photoRev{Rev: cur.Rev + 1, T: time.Now().Unix(), By: user, Op: "edit", Summary: clean(in.Summary, 200)}
	if undo {
		var src *photoRev
		for i := range d.Revs {
			if d.Revs[i].Rev == in.Rev {
				src = &d.Revs[i]
			}
		}
		if src == nil || src.Rev == cur.Rev {
			apiErr(w, 400, "bad_rev", "that revision cannot be restored")
			return
		}
		nf, rev.Op, rev.UndoOf = src.Fields, "undo", src.Rev
		if rev.Summary == "" {
			rev.Summary = fmt.Sprintf("restored revision %d", src.Rev)
		}
	} else {
		if in.BaseRev != cur.Rev {
			apiErr(w, 409, "conflict", fmt.Sprintf("someone changed this photo (now revision %d); reload and try again", cur.Rev))
			return
		}
		var raw map[string]json.RawMessage
		if json.Unmarshal(in.Fields, &raw) != nil || len(raw) == 0 {
			apiErr(w, 400, "no_fields", "fields is empty")
			return
		}
		for k := range raw {
			if !photoEditable[k] {
				apiErr(w, 400, "bad_field", "this field cannot be edited: "+k)
				return
			}
		}
		b, _ := json.Marshal(raw)
		if json.Unmarshal(b, &nf) != nil {
			apiErr(w, 400, "bad_field", "a field has the wrong kind of value")
			return
		}
		if rev.Summary == "" {
			rev.Summary = "edited"
		}
	}
	if err := checkPhotoFields(&nf); err != nil {
		apiErr(w, 400, "bad_fields", err.Error())
		return
	}
	nf.Creator = cur.Fields.Creator
	rev.Fields = nf
	d.Revs = append(d.Revs, rev)
	phSave(d)
	apiOut(w, r, 0, map[string]any{"ok": true, "rev": rev.Rev})
}

func photoReport(w http.ResponseWriter, r *http.Request, id string) {
	d := phAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such photo")
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in)
	who := acctAddrHash(clientIP(r))
	for _, x := range d.Reports {
		if x.Who == who {
			apiOut(w, r, 0, map[string]any{"ok": true, "note": "you already reported this photo"})
			return
		}
	}
	d.Reports = append(d.Reports, modelReport{T: time.Now().Unix(), Who: who, Reason: clean(in.Reason, 200)})
	if len(d.Reports) >= photoReportHide && d.Status == "live" {
		d.Status = "hidden"
	}
	phSave(d)
	apiOut(w, r, 0, map[string]any{"ok": true, "hidden": d.Status == "hidden"})
}

func photoDelete(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := modelUser(r)
	if !ok {
		apiErr(w, 401, "key_needed", "please log in first")
		return
	}
	d := phAll[id]
	if d == nil || d.Status == "removed" {
		apiErr(w, 404, "not_found", "no such photo")
		return
	}
	if d.Owner != user {
		apiErr(w, 403, "not_owner", "only the owner can remove a photo")
		return
	}
	d.Status = "removed"
	d.Revs = append(d.Revs, photoRev{Rev: d.cur().Rev + 1, T: time.Now().Unix(), By: user, Op: "edit", Summary: "removed by the owner", Fields: d.cur().Fields})
	os.Remove(filepath.Join(photosDir, d.ID+".jpg"))
	phSave(d)
	apiOut(w, r, 0, map[string]any{"ok": true})
}

func init() {
	http.HandleFunc("/api/v1/photos", apiPhotos)
	http.HandleFunc("/api/v1/photos/", apiPhotos)
}
