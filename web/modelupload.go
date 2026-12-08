package main

// Chunked uploads of community 3D models. A model can be up to 500 MB (250 MB per file), more than one web request may carry (Cloudflare refuses
// requests over 100 MB), so the browser sends the files in pieces of 16 MB:
//
//   POST   /api/v1/models/uploads                 {"files":[{"name":"a.obj","size":123},...]}   -> {"id":"u_...","chunk":16777216}
//   PUT    /api/v1/models/uploads/<id>/<n>?offset=O   the raw bytes of piece of file number n starting at byte O  -> {"received":N}
//   GET    /api/v1/models/uploads/<id>            how much of each file has arrived (to resume after a break)
//   POST   /api/v1/models/uploads/<id>/finish     {"meta":{...},"rights":"yes"}   -> 202 {"id":"m_..."}   (the model is then checked in the background)
//   DELETE /api/v1/models/uploads/<id>            throw the upload away
//
// NOTHING IS KEPT IN MEMORY: every piece is copied straight from the request to the file on disk (<data>/models/up-<id>/f<n>), so the server uses almost no
// memory however large the model is. The pieces of a file must arrive in order; a piece that starts at the wrong place is answered with the number of
// bytes that did arrive, so the browser can carry on from there. These routes do not take the models lock while data arrives.
// When the upload is finished, the folder becomes <id>.work and modelProcess (modelupload.go) converts, checks, shrinks and blurs the model from disk.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	modelMaxBytes         = 500 << 20 // all files of one model together
	modelMaxFile          = 250 << 20
	modelChunk            = 16 << 20 // the size of a piece the page sends
	modelChunkMax         = 32 << 20 // the most a piece may hold
	modelMaxGLB           = 700 << 20
	uploadSessionTTL      = 24 * time.Hour
)

type upFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type upSession struct {
	ID      string   `json:"id"`
	User    string   `json:"user"`
	Created int64    `json:"created"`
	Files   []upFile `json:"files"`
	Kind    string   `json:"kind,omitempty"` // "make": pictures or a video that ODX turns into a model (makemodel.go)
}

var upLocks sync.Map // session id -> *sync.Mutex (one piece is written at a time per session)

func upLock(id string) *sync.Mutex {
	m, _ := upLocks.LoadOrStore(id, &sync.Mutex{})
	return m.(*sync.Mutex)
}

func upDir(id string) string { return filepath.Join(modelsDir, "up-"+id) }

func validUpID(id string) bool {
	if len(id) != 10 || !strings.HasPrefix(id, "u_") {
		return false
	}
	for _, c := range id[2:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func upLoad(id string) (*upSession, error) {
	b, err := os.ReadFile(filepath.Join(upDir(id), "session.json"))
	if err != nil {
		return nil, err
	}
	var s upSession
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func freeBytes(dir string) int64 {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 1 << 60
	}
	return int64(st.Bavail) * int64(st.Bsize)
}

// modelUploads routes /api/v1/models/uploads... (parts[0] is "uploads"). The models lock is NOT held here.
func modelUploads(w http.ResponseWriter, r *http.Request, parts []string) {
	user, ok := modelUser(r)
	if !ok {
		apiErr(w, 401, "key_needed", "please log in first")
		return
	}
	switch {
	case len(parts) == 1 && r.Method == http.MethodPost:
		uploadStart(w, r, user)
	case len(parts) == 2 && (r.Method == http.MethodGet || r.Method == http.MethodDelete):
		uploadStatus(w, r, user, parts[1], r.Method == http.MethodDelete)
	case len(parts) == 3 && parts[2] == "finish" && r.Method == http.MethodPost:
		uploadFinish(w, r, user, parts[1])
	case len(parts) == 3 && r.Method == http.MethodPut:
		uploadChunk(w, r, user, parts[1], parts[2])
	default:
		apiErr(w, 404, "not_found", "unknown address")
	}
}

func uploadStart(w http.ResponseWriter, r *http.Request, user string) {
	var in struct {
		Files []upFile `json:"files"`
		Kind  string   `json:"kind"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 128<<10)).Decode(&in) != nil || len(in.Files) == 0 {
		apiErr(w, 400, "bad_json", "send the list of files: {\"files\":[{\"name\":...,\"size\":...}]}")
		return
	}
	mk := in.Kind == "make"
	if mk { // making a model from photos is switched off: there is no machine that could compute it
		apiErr(w, 503, "switched_off", "making a 3D model from photos or a video is switched off; finished models can still be uploaded")
		return
	}
	maxFiles, maxFile, maxTotal := int(convMaxFiles), int64(modelMaxFile), int64(modelMaxBytes)
	if mk {
		maxFiles, maxFile, maxTotal = makeMaxFiles, makeMaxFile, makeMaxTotal
	}
	if len(in.Files) > maxFiles {
		apiErr(w, 400, "too_many_files", fmt.Sprintf("at most %d files can be sent", maxFiles))
		return
	}
	seen := map[string]bool{}
	var total int64
	for i := range in.Files {
		f := &in.Files[i]
		f.Name = baseName(f.Name)
		if mk {
			if !makeExts[strings.ToLower(path.Ext(f.Name))] {
				apiErr(w, 400, "bad_file", "the file "+f.Name+" is not a kind that can be sent: use .jpg, .png, .mp4 or .mov")
				return
			}
		} else if !convExts[path.Ext(f.Name)] {
			apiErr(w, 400, "bad_file", "the file "+f.Name+" is not a kind that can be sent: use .glb, .gltf (+ .bin and pictures), .obj (+ .mtl and pictures), .ply or .stl (no zip files)")
			return
		}
		if seen[f.Name] {
			apiErr(w, 400, "bad_file", "two files are called "+f.Name)
			return
		}
		seen[f.Name] = true
		if f.Size <= 0 || f.Size > maxFile {
			apiErr(w, 413, "too_big", fmt.Sprintf("the file %s is empty or larger than %d MB", f.Name, maxFile>>20))
			return
		}
		total += f.Size
	}
	if total > maxTotal {
		apiErr(w, 413, "too_big", fmt.Sprintf("the files together are larger than %d MB", maxTotal>>20))
		return
	}
	// the account's uploads of the day, and its open uploads
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		apiErr(w, 500, "disk", "could not store the model")
		return
	}
	need := total*4 + (2 << 30)
	if mk {
		need = total*2 + (2 << 30)
	}
	if freeBytes(modelsDir) < need {
		apiErr(w, 507, "disk_full", "the server does not have room for this model right now; please try again later")
		return
	}
	now := time.Now().Unix()
	id := "u_" + acctRand(4)
	if err := os.MkdirAll(upDir(id), 0o700); err != nil {
		apiErr(w, 500, "disk", "could not store the model")
		return
	}
	s := upSession{ID: id, User: user, Created: now, Files: in.Files}
	if mk {
		s.Kind = "make"
	}
	b, _ := json.Marshal(s)
	if err := os.WriteFile(filepath.Join(upDir(id), "session.json"), b, 0o600); err != nil {
		os.RemoveAll(upDir(id))
		apiErr(w, 500, "disk", "could not store the model")
		return
	}
	apiOut(w, r, 0, map[string]any{"id": id, "chunk": modelChunk})
}

func uploadSessionOf(w http.ResponseWriter, user, id string) *upSession {
	if !validUpID(id) {
		apiErr(w, 404, "not_found", "no such upload")
		return nil
	}
	s, err := upLoad(id)
	if err != nil || s.User != user {
		apiErr(w, 404, "not_found", "no such upload")
		return nil
	}
	return s
}

func receivedOf(id string, i int) int64 {
	st, err := os.Stat(filepath.Join(upDir(id), "f"+strconv.Itoa(i)))
	if err != nil {
		return 0
	}
	return st.Size()
}

func uploadStatus(w http.ResponseWriter, r *http.Request, user, id string, cancel bool) {
	s := uploadSessionOf(w, user, id)
	if s == nil {
		return
	}
	if cancel {
		l := upLock(id)
		l.Lock()
		os.RemoveAll(upDir(id))
		l.Unlock()
		upLocks.Delete(id)
		apiOut(w, r, 0, map[string]any{"ok": true})
		return
	}
	type fs struct {
		Name     string `json:"name"`
		Size     int64  `json:"size"`
		Received int64  `json:"received"`
	}
	out := make([]fs, len(s.Files))
	for i, f := range s.Files {
		out[i] = fs{f.Name, f.Size, receivedOf(id, i)}
	}
	apiOut(w, r, 0, map[string]any{"id": id, "files": out})
}

func uploadChunk(w http.ResponseWriter, r *http.Request, user, id, idxS string) {
	s := uploadSessionOf(w, user, id)
	if s == nil {
		return
	}
	idx, err := strconv.Atoi(idxS)
	if err != nil || idx < 0 || idx >= len(s.Files) {
		apiErr(w, 404, "not_found", "no such file in this upload")
		return
	}
	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil || offset < 0 {
		apiErr(w, 400, "bad_offset", "offset=<byte where this piece starts>")
		return
	}
	l := upLock(id)
	l.Lock()
	defer l.Unlock()
	p := filepath.Join(upDir(id), "f"+strconv.Itoa(idx))
	have := receivedOf(id, idx)
	size := s.Files[idx].Size
	if offset != have {
		w.WriteHeader(409)
		apiOut(w, r, 0, map[string]any{"error": map[string]string{"code": "offset", "message": "this piece does not follow what has arrived; carry on from the byte in received"}, "received": have})
		return
	}
	room := size - have
	if room <= 0 {
		apiOut(w, r, 0, map[string]any{"received": have, "done": true})
		return
	}
	limit := min(room, int64(modelChunkMax))
	if r.ContentLength > limit {
		apiErr(w, 413, "too_big", "this piece is larger than allowed")
		return
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		apiErr(w, 500, "disk", "could not store the model")
		return
	}
	n, err := io.Copy(f, io.LimitReader(r.Body, limit+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil || n > limit {
		os.Truncate(p, have) // keep the file as it was, so the piece can be sent again
		if n > limit {
			apiErr(w, 413, "too_big", "this piece is larger than allowed")
		} else {
			apiErr(w, 400, "bad_upload", "the piece could not be read; please send it again")
		}
		return
	}
	apiOut(w, r, 0, map[string]any{"received": have + n, "done": have+n == size})
}

func uploadFinish(w http.ResponseWriter, r *http.Request, user, id string) {
	s := uploadSessionOf(w, user, id)
	if s == nil {
		return
	}
	l := upLock(id)
	l.Lock()
	defer l.Unlock()
	for i, f := range s.Files {
		if receivedOf(id, i) != f.Size {
			apiErr(w, 400, "incomplete", "the file "+f.Name+" has not arrived completely yet")
			return
		}
	}
	var in struct {
		Meta   modelFields `json:"meta"`
		Rights string      `json:"rights"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&in) != nil {
		apiErr(w, 400, "bad_meta", "send {\"meta\":{...},\"rights\":\"yes\"}")
		return
	}
	fields := in.Meta
	if in.Rights != "yes" {
		apiErr(w, 400, "rights", "you must confirm that the model is your own work or that you may share it (rights=yes)")
		return
	}
	if fields.Licence == "" {
		fields.Licence = "CC-BY-4.0"
	}
	if !modelLicences[fields.Licence] {
		apiErr(w, 400, "licence", "every model is published under CC BY 4.0 (CC-BY-4.0)")
		return
	}
	if fields.Creator == "" {
		fields.Creator = user
	}
	if err := checkFields(&fields); err != nil {
		apiErr(w, 400, "bad_fields", err.Error())
		return
	}
	mdMu.Lock()
	mdLoadAll()
	now := time.Now().Unix()
	mid := "m_" + acctRand(4)
	if err := os.Rename(upDir(id), filepath.Join(modelsDir, mid+".work")); err != nil {
		mdMu.Unlock()
		apiErr(w, 500, "disk", "could not store the model")
		return
	}
	var total int64
	for _, f := range s.Files {
		total += f.Size
	}
	d := &modelDoc{ID: mid, Owner: user, Size: total, Created: now, Status: "processing",
		Revs: []modelRev{{Rev: 1, T: now, By: user, Op: "create", Summary: "uploaded", Fields: fields}}}
	if err := mdSave(d); err != nil {
		mdMu.Unlock()
		os.Rename(filepath.Join(modelsDir, mid+".work"), upDir(id))
		apiErr(w, 500, "disk", "could not store the model")
		return
	}
	mdAll[mid] = d
	mdMu.Unlock()
	upLocks.Delete(id)
	if s.Kind == "make" {
		go makeProcess(mid)
	} else {
		go modelProcess(mid)
	}
	w.WriteHeader(202)
	apiOut(w, r, 0, map[string]any{"id": mid, "status": "processing", "page": "https://earth.flowsearch.org/?model=" + mid})
}

var procMu sync.Mutex // one model is checked at a time (it is heavy work)

// modelProcess makes an uploaded model safe to publish, all from disk: the files are converted to one .glb, the .glb is checked, the pictures are shrunk,
// cleaned and blurred, and the result is stored. The model is then live (or failed, with the reason). The folder <id>.work is removed at the end.
func modelProcess(id string) {
	procMu.Lock()
	defer procMu.Unlock()
	work := filepath.Join(modelsDir, id+".work")
	defer os.RemoveAll(work)
	fail := func(err error) {
		mdMu.Lock()
		defer mdMu.Unlock()
		if d := mdAll[id]; d != nil {
			d.Status, d.Error = "failed", err.Error()
			mdSave(d)
		}
	}
	b, err := os.ReadFile(filepath.Join(work, "session.json"))
	var s upSession
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	if err != nil {
		fail(fmt.Errorf("the uploaded files were lost; please upload the model again"))
		return
	}
	files := map[string]string{}
	for i, f := range s.Files {
		files[f.Name] = filepath.Join(work, "f"+strconv.Itoa(i))
	}
	glb, err := convertUpload(files, work)
	if err != nil {
		fail(err)
		return
	}
	if err := checkGLBFile(glb); err != nil {
		fail(err)
		return
	}
	final := filepath.Join(work, "final.glb")
	info, err := shrinkGLBFile(glb, final, modelTextureMax, work)
	if err != nil {
		fail(err)
		return
	}
	st, err := os.Stat(final)
	if err != nil {
		fail(err)
		return
	}
	if st.Size() > modelMaxGLB {
		fail(fmt.Errorf("the finished model is larger than %d MB; please reduce the mesh or the pictures", modelMaxGLB>>20))
		return
	}
	h := sha256.New()
	if f, err := os.Open(final); err == nil {
		io.Copy(h, f)
		f.Close()
	}
	sum := hex.EncodeToString(h.Sum(nil))
	mdMu.Lock()
	defer mdMu.Unlock()
	d := mdAll[id]
	if d == nil {
		return
	}
	for _, o := range mdAll {
		if o.ID != id && o.SHA == sum && o.Status != "removed" && o.Status != "failed" {
			d.Status, d.Error = "failed", "this exact model is already uploaded as "+o.ID
			mdSave(d)
			return
		}
	}
	if err := os.Rename(final, filepath.Join(modelsDir, id+".glb")); err != nil {
		d.Status, d.Error = "failed", "could not store the model"
		mdSave(d)
		return
	}
	d.Size, d.SHA, d.Privacy, d.Status, d.Error = st.Size(), sum, info, "live", ""
	mdSave(d)
}

// uploadJanitor removes what an upload that was never finished left behind (every half hour; also once at the start)
func uploadJanitor() {
	for {
		now := time.Now()
		if dirs, _ := filepath.Glob(filepath.Join(modelsDir, "up-u_*")); len(dirs) > 0 {
			for _, d := range dirs {
				if s, err := upLoad(strings.TrimPrefix(filepath.Base(d), "up-")); err != nil || now.Unix()-s.Created > int64(uploadSessionTTL/time.Second) {
					if st, e := os.Stat(d); e == nil && now.Sub(st.ModTime()) > time.Hour {
						os.RemoveAll(d)
					}
				}
			}
		}
		if dirs, _ := filepath.Glob(filepath.Join(modelsDir, "pics-*")); len(dirs) > 0 {
			for _, d := range dirs {
				if st, e := os.Stat(d); e == nil && now.Sub(st.ModTime()) > 3*time.Hour {
					os.RemoveAll(d)
				}
			}
		}
		time.Sleep(30 * time.Minute)
	}
}

func init() { go uploadJanitor() }
