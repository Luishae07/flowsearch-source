// flowgit is Flowsearch's small, read-only Git smart-HTTP server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var repoRoot string

func repoPath(name string) (string, error) {
	name = strings.Trim(name, "/")
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, "\\\x00") {
		return "", errors.New("invalid repository")
	}
	if !strings.HasSuffix(name, ".git") {
		name += ".git"
	}
	p := filepath.Join(repoRoot, filepath.FromSlash(name))
	rel, err := filepath.Rel(repoRoot, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("invalid repository")
	}
	if _, err := os.Stat(p); err != nil {
		return "", errors.New("repository not found")
	}
	return p, nil
}

func runUploadPack(w http.ResponseWriter, r *http.Request, repo string, advertise bool) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	args := []string{"upload-pack", "--stateless-rpc"}
	if advertise {
		args = append(args, "--advertise-refs")
	}
	args = append(args, "--strict", repo)
	cmd := exec.CommandContext(ctx, "git", args...)
	if !advertise {
		cmd.Stdin = r.Body
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	if err := cmd.Start(); err != nil {
		http.Error(w, "server error", 500)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if advertise {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		io.WriteString(w, "001e# service=git-upload-pack\x00")
		io.WriteString(w, "0000")
	} else {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
	}
	_, copyErr := io.Copy(w, out)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	waitErr := cmd.Wait()
	if copyErr != nil || waitErr != nil {
		log.Printf("upload-pack %s: copy=%v wait=%v", repo, copyErr, waitErr)
	}
}

func downloadArchive(w http.ResponseWriter, r *http.Request, repo, format, filename string) {
	cmd := exec.CommandContext(r.Context(), "git", "archive", "--format="+format, "--prefix=flowsearch-source/", "main")
	cmd.Dir = repo
	out, err := cmd.StdoutPipe()
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	if err := cmd.Start(); err != nil {
		http.Error(w, "server error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, copyErr := io.Copy(w, out)
	if waitErr := cmd.Wait(); copyErr != nil || waitErr != nil {
		log.Printf("archive %s: copy=%v wait=%v", repo, copyErr, waitErr)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if r.Method == http.MethodGet && (name == "" || name == "index.html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html><meta name="viewport" content="width=device-width"><title>Flowsearch Mirror</title><style>body{font:16px system-ui;max-width:760px;margin:12vh auto;padding:0 24px;background:#101820;color:#eef}a{color:#7dd3fc}.btn{display:inline-block;background:#38bdf8;color:#082f49;padding:10px 14px;border-radius:7px;text-decoration:none;margin:4px 4px 4px 0}code{background:#1e293b;padding:3px 6px;border-radius:4px}</style><h1>Flowsearch Mirror</h1><p>Our own source mirror, served by Flowsearch.</p><p><a class="btn" href="/Luishae07/flowsearch-source/archive/main.zip">Download ZIP</a><a class="btn" href="/Luishae07/flowsearch-source/archive/main.tar.gz">Download TAR.GZ</a></p><p>Or clone with <code>git clone https://mirror.flowsearch.org/Luishae07/flowsearch-source.git</code></p>`)
		return
	}
	if r.Method == http.MethodGet && strings.HasSuffix(name, "/archive/main.zip") {
		repo, err := repoPath(strings.TrimSuffix(name, "/archive/main.zip"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		downloadArchive(w, r, repo, "zip", "flowsearch-source.zip")
		return
	}
	if r.Method == http.MethodGet && strings.HasSuffix(name, "/archive/main.tar.gz") {
		repo, err := repoPath(strings.TrimSuffix(name, "/archive/main.tar.gz"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		downloadArchive(w, r, repo, "tar.gz", "flowsearch-source.tar.gz")
		return
	}
	if strings.HasSuffix(name, "/info/refs") {
		if r.URL.Query().Get("service") != "git-upload-pack" {
			http.Error(w, "unsupported service", 400)
			return
		}
		repo, err := repoPath(strings.TrimSuffix(name, "/info/refs"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		runUploadPack(w, r, repo, true)
		return
	}
	if strings.HasSuffix(name, "/git-upload-pack") && r.Method == http.MethodPost {
		repo, err := repoPath(strings.TrimSuffix(name, "/git-upload-pack"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		runUploadPack(w, r, repo, false)
		return
	}
	http.NotFound(w, r)
}

func main() {
	addr := flag.String("listen", "127.0.0.1:8890", "listen address")
	flag.StringVar(&repoRoot, "root", "/srv/uploads/flowsearch-repos", "repository root")
	flag.Parse()
	if err := os.MkdirAll(repoRoot, 0750); err != nil {
		log.Fatal(err)
	}
	log.Printf("flowgit serving %s on %s", repoRoot, *addr)
	if err := http.ListenAndServe(*addr, http.HandlerFunc(handler)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
