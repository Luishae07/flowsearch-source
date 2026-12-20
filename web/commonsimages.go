package main

// Public-domain and CC0 photos from Wikimedia Commons in the picture search (collected by cmd/commonsimages). Like the
// NASA ones they come from our own address. They are kept as JPEG XL (the JPEG repacked without loss) and given out as
// JPEG XL, or unpacked again for a browser that cannot show it.
//
//	/images/commons/<file name>

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const commonsPicDir = "/media/data/flowsearch-images/commons"

// Only collected pictures are served: without this anyone could have any Commons file shown under our name (unfiltered)
// and fill the disk. The list is what cmd/commonsimages has written; new lines are read as they come.
const commonsList = "/media/data/commons-images/index/articles-commons.jsonl"

var commonsKnown = struct {
	sync.Mutex
	files  map[string]bool
	offset int64
	looked time.Time
}{files: map[string]bool{}}

func commonsCollected(name string) bool {
	k := &commonsKnown
	k.Lock()
	defer k.Unlock()
	if time.Since(k.looked) > time.Minute {
		k.looked = time.Now()
		if f, err := os.Open(commonsList); err == nil {
			defer f.Close()
			if _, err := f.Seek(k.offset, io.SeekStart); err == nil {
				in := bufio.NewReader(f)
				for {
					line, err := in.ReadBytes('\n')
					if err != nil {
						break // a line still being written is read next time
					}
					k.offset += int64(len(line))
					var rec struct {
						Meta struct {
							File string `json:"file"`
						} `json:"meta"`
					}
					if json.Unmarshal(line, &rec) == nil && rec.Meta.File != "" {
						k.files[rec.Meta.File] = true
					}
				}
			}
		}
	}
	return k.files[name]
}

func commonsPicture(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/images/commons/")
	if name == "" || len(name) > 240 || strings.ContainsAny(name, "/\\?#|") || !strings.HasSuffix(strings.ToLower(name), ".jpg") && !strings.HasSuffix(strings.ToLower(name), ".jpeg") || !commonsCollected(name) {
		http.NotFound(w, r)
		return
	}
	sum := sha256.Sum256([]byte(name))
	path := filepath.Join(commonsPicDir, hex.EncodeToString(sum[:16])+".jxl")
	if _, err := os.Stat(path); err != nil {
		nasaFetchQ <- struct{}{}
		err := commonsDownload(r.Context(), name, path)
		<-nasaFetchQ
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Vary", "Accept")
	w.Header().Set("Cache-Control", "public, max-age=604800")
	if strings.Contains(r.Header.Get("Accept"), "image/jxl") {
		w.Header().Set("Content-Type", "image/jxl")
		http.ServeFile(w, r, path)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	jpg, err := exec.CommandContext(ctx, "djxl", path, "-", "--output_format", "jpeg", "--quiet").Output()
	if err != nil {
		http.Error(w, "picture not readable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(jpg)
}

func commonsDownload(ctx context.Context, name, path string) error {
	if err := os.MkdirAll(commonsPicDir, 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://commons.wikimedia.org/wiki/Special:FilePath/"+url.PathEscape(name)+"?width=500", nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "FlowsearchImages/1.0 (https://flowsearch.org/bots)")
	resp, err := nasaGet.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/jpeg" {
		return fmt.Errorf("Commons answered %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(commonsPicDir, "download-*.jpg")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, io.LimitReader(resp.Body, 10<<20))
	tmp.Close()
	if err != nil {
		return err
	}
	made := tmp.Name() + ".jxl"
	defer os.Remove(made)
	if err := exec.CommandContext(ctx, "cjxl", tmp.Name(), made, "--lossless_jpeg=1", "--quiet").Run(); err != nil {
		return err
	}
	return os.Rename(made, path)
}
