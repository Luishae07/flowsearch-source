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

func mirrorPage() string {
	return `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Flowsearch source mirror</title><style>
:root{font-family:ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif;color:#20242a;background:#f6f7f8}*{box-sizing:border-box}body{margin:0}.shell{max-width:920px;margin:0 auto;padding:28px 24px 72px}.top{display:flex;justify-content:space-between;align-items:center;border-bottom:1px solid #dfe3e7;padding-bottom:22px}.wordmark{font-weight:750;letter-spacing:-.02em;color:#111}.top a{color:#69737d;text-decoration:none;font-size:14px}.intro{padding:76px 0 42px;max-width:650px}.kicker{color:#64717d;font-size:13px;font-weight:650;letter-spacing:.08em;text-transform:uppercase}.intro h1{font-size:clamp(38px,6vw,60px);letter-spacing:-.055em;line-height:1.02;font-weight:720;margin:14px 0 18px;color:#15191d}.intro p{font-size:18px;line-height:1.55;color:#5d6872;margin:0}.repo{background:#fff;border:1px solid #dfe3e7;border-radius:12px;box-shadow:0 7px 22px #17202a0b}.repohead{padding:23px 24px;border-bottom:1px solid #e8ebee}.repohead h2{font-size:20px;margin:0 0 7px;color:#20242a}.repohead p{font-size:14px;color:#707a84;margin:0}.repohead code{font-family:ui-monospace,SFMono-Regular,Consolas,monospace;color:#4f5963}.actions{display:flex;gap:10px;padding:18px 24px;flex-wrap:wrap}.button{display:inline-block;padding:10px 14px;border:1px solid #cbd2d8;border-radius:7px;color:#252b31;text-decoration:none;font-size:14px;font-weight:650;background:#fff}.button:hover{background:#f3f5f6;border-color:#aab4bd}.button.primary{background:#1d252c;color:#fff;border-color:#1d252c}.clone{margin:0 24px 23px;padding:13px 15px;border-radius:7px;background:#f4f5f6;color:#4e5963;overflow:auto;white-space:nowrap;font:13px ui-monospace,SFMono-Regular,Consolas,monospace}.foot{color:#89929a;font-size:13px;margin-top:22px}@media(max-width:600px){.shell{padding:20px 17px 50px}.intro{padding:56px 0 32px}.top a{display:none}}
</style><div class="shell"><header class="top"><div class="wordmark">Flowsearch</div><a href="https://flowsearch.org">flowsearch.org ↗</a></header><main><section class="intro"><div class="kicker">Source mirror</div><h1>Flowsearch source</h1><p>A public, independent copy of the project source. Clone it with Git or download the current main branch as an archive.</p></section><section class="repo"><div class="repohead"><h2>Luishae07 / flowsearch-source</h2><p>Branch <code>main</code> · Git smart HTTP</p></div><div class="actions"><a class="button primary" href="/Luishae07/flowsearch-source/archive/main.zip">Download ZIP</a><a class="button" href="/Luishae07/flowsearch-source/archive/main.tar.gz">Download TAR.GZ</a></div><div class="clone">git clone https://mirror.flowsearch.org/Luishae07/flowsearch-source.git</div></section></main><footer class="foot">Maintained by Flowsearch.</footer></div></html>`
}

func handler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if r.Method == http.MethodGet && (name == "" || name == "index.html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page := mirrorPage()
		page = strings.Replace(page, "</html>", `<style>:root{background:#111315;color:#e5e7eb}body{background:#111315}.shell{max-width:860px}.wordmark{display:none}.top{border-color:#2b3035}.top a{color:#9aa3ad}.intro h1{color:#f3f4f6}.intro p{color:#a7afb8}.kicker{color:#9aa3ad}.repo{background:#191c20;border-color:#30363d;box-shadow:none}.repohead{border-color:#30363d}.repohead h2{color:#f3f4f6}.repohead p{color:#9aa3ad}.repohead code{color:#c7d0d9}.button{background:#191c20;color:#e5e7eb;border-color:#454d55}.button:hover{background:#24292f;border-color:#64707b}.button.primary{background:#e5e7eb;color:#17191c;border-color:#e5e7eb}.clone{background:#111315;color:#b5bec8;border-color:#30363d}.foot{color:#727c86}</style>`+threeD+globe+`</html>`, 1)
		io.WriteString(w, page)
		return
		io.WriteString(w, `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Flowsearch Mirror</title><style>
:root{color-scheme:dark;font-family:Inter,ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;background:#07111f;color:#e8f0fb}*{box-sizing:border-box}body{margin:0;min-height:100vh;background:radial-gradient(circle at 20% 0,#123b55 0,transparent 42%),linear-gradient(145deg,#07111f,#0b1728 65%,#10273a)}.wrap{max-width:920px;margin:auto;padding:28px 22px 70px}.nav{display:flex;justify-content:space-between;align-items:center;color:#8da6bf;font-size:14px}.brand{display:flex;align-items:center;gap:10px;color:#fff;font-weight:750;font-size:18px}.mark{display:grid;place-items:center;width:34px;height:34px;border-radius:11px;background:linear-gradient(135deg,#62e6c8,#55a8ff);color:#061322;font-size:20px;box-shadow:0 8px 26px #45c8df44}.hero{padding:86px 0 42px;max-width:700px}.eyebrow{color:#66e3c9;letter-spacing:.13em;text-transform:uppercase;font-size:12px;font-weight:750}.hero h1{font-size:clamp(42px,8vw,78px);line-height:.98;letter-spacing:-.06em;margin:15px 0 20px}.hero p{color:#a7bad0;font-size:19px;line-height:1.55;margin:0}.card{border:1px solid #ffffff1a;background:#ffffff0b;backdrop-filter:blur(16px);border-radius:22px;padding:24px;box-shadow:0 22px 70px #0005}.repo{display:flex;justify-content:space-between;gap:20px;align-items:center}.repo h2{margin:0 0 7px;font-size:22px}.repo p{margin:0;color:#9eb2c8}.dot{display:inline-block;width:9px;height:9px;background:#54e0ad;border-radius:50%;margin-right:8px;box-shadow:0 0 14px #54e0ad}.buttons{display:flex;flex-wrap:wrap;gap:10px;margin-top:24px}.btn{display:inline-flex;align-items:center;gap:8px;border:1px solid #ffffff20;background:#ffffff0d;color:#eef8ff;padding:11px 15px;border-radius:10px;text-decoration:none;font-weight:700}.btn.primary{background:#62e6c8;color:#06201e;border-color:transparent}.btn:hover{transform:translateY(-1px);filter:brightness(1.08)}.clone{margin-top:16px;background:#050b14;border:1px solid #ffffff14;border-radius:11px;padding:13px 15px;color:#a8bed2;overflow:auto;white-space:nowrap}code{color:#d9fdf1}footer{margin-top:26px;color:#748ba4;font-size:13px}@media(max-width:620px){.hero{padding-top:62px}.repo{display:block}.repo .buttons{margin-top:20px}}
</style><div class="wrap"><nav class="nav"><div class="brand"><span class="mark">✦</span> Flowsearch</div><span>source mirror · online</span></nav><main class="hero"><div class="eyebrow">Flowsearch infrastructure</div><h1>Code, without the maze.</h1><p>A fast, independent mirror for Flowsearch source code. Download an archive or clone the repository over Git smart HTTP.</p></main><section class="card"><div class="repo"><div><h2><span class="dot"></span>flowsearch-source</h2><p>Luishae07 / main branch</p></div><div class="buttons"><a class="btn primary" href="/Luishae07/flowsearch-source/archive/main.zip">↓ Download ZIP</a><a class="btn" href="/Luishae07/flowsearch-source/archive/main.tar.gz">↓ TAR.GZ</a></div></div><div class="clone"><code>git clone https://mirror.flowsearch.org/Luishae07/flowsearch-source.git</code></div></section><footer>Served by Flowsearch · Git-compatible smart HTTP</footer></div></html>`)
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(name, "globe/") {
		serveAsset(w, r, name)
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
