package main

// "Make a 3D model from photos or a video": the person uploads pictures (or a video) to /models/make, and a GitHub Codespace runs ODX (OpenDroneMap's
// engine, https://github.com/WebODM/ODX, AGPL-3.0) on them. When it is done, the textured model is fetched back and goes through the same checks as every
// uploaded model (converted, pictures shrunk to 2048 px and cleaned, faces and number plates blurred) before it goes live.
//
//   * The pictures arrive with the same chunked, disk-only upload as models (modelupload.go, kind "make"). Nothing is held in memory.
//   * They are streamed to the Codespace (a tar over `gh codespace ssh`), ODX runs there in Docker, and the result is streamed back. The photos and the
//     ODX files in the Codespace are deleted afterwards, and the Codespace is stopped when no job is waiting.
//   * One job runs at a time. The page shows the stage (modelDoc.Stage). ODX needs about 20 to 60 minutes for 100 photos.
//   * The Codespace is odxCodespace (made on the Luishae07/flowsearch repo, 4 cores / 15 GB). The GitHub token is /srv/secrets/github_token.txt.

import (
	"archive/tar"
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	odxCodespace = envOr("ODX_CODESPACE", "odx-models-wrp997vjj499fv94x")
	makeExts     = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".mp4": true, ".mov": true}
	odxMu        sync.Mutex   // one job at a time in the Codespace
	odxJobs      atomic.Int32 // jobs running or waiting
	odxStageRe   = regexp.MustCompile(`Running (\w+) stage`)
)

const (
	makeMaxFiles = 400
	makeMaxFile  = 2 << 30
	makeMaxTotal = 4 << 30
	odxArgs      = "--texturing-single-material --pc-quality medium --feature-quality medium --mesh-size 200000 --video-limit 250 --video-resolution 2400 --skip-orthophoto --skip-report --optimize-disk-space --max-concurrency 4"
)

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

var odxStages = map[string]string{
	"dataset": "Reading the photos", "split": "Preparing", "merge": "Preparing", "opensfm": "Finding where each photo was taken",
	"openmvs": "Building the surface", "odm_filterpoints": "Cleaning the points", "odm_meshing": "Making the mesh",
	"mvs_texturing": "Painting the textures", "odm_georeferencing": "Placing the model", "odm_dem": "Finishing", "odm_orthophoto": "Finishing",
	"odm_report": "Finishing", "odm_postprocess": "Finishing",
}

func odxGh(ctx context.Context, args ...string) (*exec.Cmd, error) {
	tok, err := os.ReadFile("/srv/secrets/github_token.txt")
	if err != nil {
		return nil, fmt.Errorf("the 3D computer is not set up on this server")
	}
	bin, err := exec.LookPath("gh")
	if err != nil {
		return nil, fmt.Errorf("the 3D computer is not set up on this server")
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(os.Environ(), "GH_TOKEN="+strings.TrimSpace(string(tok)), "GH_PROMPT_DISABLED=1", "NO_COLOR=1")
	if os.Getenv("HOME") == "" { // the web server runs without HOME, and gh keeps its ssh key and settings there
		cmd.Env = append(cmd.Env, "HOME=/root")
	}
	return cmd, nil
}

// remote runs a shell command in the Codespace
func remote(ctx context.Context, script string) (*exec.Cmd, error) {
	return odxGh(ctx, "codespace", "ssh", "-c", odxCodespace, "--", script)
}

func makeStage(id, text string) {
	mdMu.Lock()
	if d := mdAll[id]; d != nil && (d.Status == "processing" || text == "") {
		d.Stage = text
		mdSave(d)
	}
	mdMu.Unlock()
}

func makeFail(id, work, why string) {
	mdMu.Lock()
	if d := mdAll[id]; d != nil {
		d.Status, d.Error, d.Stage = "failed", why, ""
		mdSave(d)
	}
	mdMu.Unlock()
	os.RemoveAll(work)
}

func makeProcess(id string) {
	work := filepath.Join(modelsDir, id+".work")
	odxJobs.Add(1)
	defer func() {
		// the job's files in the Codespace are deleted, and the Codespace is stopped when nobody is waiting
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		if c, err := remote(ctx, "rm -rf /workspaces/jobs/"+id); err == nil {
			c.Run()
		}
		if odxJobs.Add(-1) == 0 {
			if c, err := odxGh(ctx, "codespace", "stop", "-c", odxCodespace); err == nil {
				c.Run()
			}
		}
	}()
	b, err := os.ReadFile(filepath.Join(work, "session.json"))
	var s upSession
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	if err != nil {
		makeFail(id, work, "the uploaded files were lost; please upload again")
		return
	}

	makeStage(id, "Waiting in the queue")
	odxMu.Lock()
	defer odxMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Hour)
	defer cancel()

	// 1. wake the Codespace up (it is started by the first connection) and make sure the tools are there
	makeStage(id, "Starting the 3D computer (about a minute)")
	c, err := remote(ctx, "mkdir -p /workspaces/jobs && (command -v mogrify >/dev/null || sudo apt-get install -y -qq imagemagick >/dev/null 2>&1) && docker image inspect webodm/odx >/dev/null 2>&1 || docker pull -q webodm/odx:latest >/dev/null; echo ready")
	if err != nil {
		makeFail(id, work, err.Error())
		return
	}
	out, err := c.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "ready") {
		tail := string(out)
		if len(tail) > 400 {
			tail = tail[len(tail)-400:]
		}
		log.Printf("odx: starting the codespace failed: %v: %s", err, tail)
		makeFail(id, work, "the 3D computer could not be started; please try again later")
		return
	}

	// 2. send the photos: a tar stream straight from the files on disk
	makeStage(id, "Sending your photos to the 3D computer")
	c, err = remote(ctx, "rm -rf /workspaces/jobs/"+id+" && mkdir -p /workspaces/jobs/"+id+"/images && tar -x -C /workspaces/jobs/"+id+"/images")
	if err != nil {
		makeFail(id, work, err.Error())
		return
	}
	pr, pw := io.Pipe()
	c.Stdin = pr
	go func() {
		tw := tar.NewWriter(pw)
		for i, f := range s.Files {
			p := filepath.Join(work, "f"+strconv.Itoa(i))
			st, e := os.Stat(p)
			if e != nil {
				pw.CloseWithError(e)
				return
			}
			if e = tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("p%04d%s", i, strings.ToLower(path.Ext(f.Name))), Mode: 0o644, Size: st.Size()}); e != nil {
				pw.CloseWithError(e)
				return
			}
			fh, e := os.Open(p)
			if e != nil {
				pw.CloseWithError(e)
				return
			}
			_, e = io.Copy(tw, fh)
			fh.Close()
			if e != nil {
				pw.CloseWithError(e)
				return
			}
		}
		pw.CloseWithError(tw.Close())
	}()
	if err := c.Run(); err != nil {
		makeFail(id, work, "the photos could not be sent to the 3D computer; please try again")
		return
	}

	// 3. ODX: the log is read line by line to show which step it is on
	makeStage(id, "Building the 3D model (20 to 60 minutes)")
	c, err = remote(ctx, "docker run --rm -v /workspaces/jobs:/datasets webodm/odx --project-path /datasets "+id+" "+odxArgs+" 2>&1")
	if err != nil {
		makeFail(id, work, err.Error())
		return
	}
	so, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		makeFail(id, work, "the 3D computer could not be reached")
		return
	}
	var last []string
	sc := bufio.NewScanner(so)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if len(last) >= 6 {
			last = last[1:]
		}
		last = append(last, line)
		if m := odxStageRe.FindStringSubmatch(line); m != nil {
			name := odxStages[m[1]]
			if name == "" {
				name = "Working (" + m[1] + ")"
			}
			makeStage(id, "Building the 3D model: "+name+" (20 to 60 minutes in all)")
		}
	}
	if err := c.Wait(); err != nil {
		why := "the 3D model could not be built"
		if len(last) > 0 {
			why += ": " + clean(last[len(last)-1], 200)
		}
		makeFail(id, work, why+". Photos with a lot of overlap (about 70%) and sharp, well lit pictures work best.")
		return
	}

	// 4. fetch the textured model: shrunk pictures, one tar stream
	makeStage(id, "Fetching the finished model")
	c, err = remote(ctx, `D=$(ls -d /workspaces/jobs/`+id+`/*texturing 2>/dev/null | head -1); [ -n "$D" ] || exit 3; cd "$D"; O=$(ls *textured_model_geo.obj 2>/dev/null | head -1); [ -n "$O" ] || exit 4; mogrify -limit memory 3GiB -limit map 6GiB -limit disk 10GiB -resize "2048x2048>" -quality 88 $(ls | grep -E '\.(jpg|png)$') >&2 || exit 5; tar -cf - "$O" "${O%.obj}.mtl" $(ls | grep -E '\.(jpg|png)$')`)
	if err != nil {
		makeFail(id, work, err.Error())
		return
	}
	so, _ = c.StdoutPipe()
	if err := c.Start(); err != nil {
		makeFail(id, work, "the 3D computer could not be reached")
		return
	}
	var res []upFile
	var total int64
	tr := tar.NewReader(so)
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			c.Process.Kill()
			c.Wait()
			makeFail(id, work, "the finished model could not be fetched")
			return
		}
		name := baseName(path.Base(h.Name))
		ext := strings.ToLower(path.Ext(name))
		if h.Typeflag != tar.TypeReg || (ext != ".obj" && ext != ".mtl" && ext != ".jpg" && ext != ".png") || h.Size > modelMaxFile || total+h.Size > modelMaxBytes || len(res) >= convMaxFiles {
			c.Process.Kill()
			c.Wait()
			makeFail(id, work, "the finished model is too large for the models page; try fewer photos")
			return
		}
		fh, e := os.OpenFile(filepath.Join(work, "r"+strconv.Itoa(len(res))), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if e != nil {
			c.Process.Kill()
			c.Wait()
			makeFail(id, work, "could not store the model")
			return
		}
		n, e := io.Copy(fh, io.LimitReader(tr, h.Size))
		fh.Close()
		if e != nil || n != h.Size {
			c.Process.Kill()
			c.Wait()
			makeFail(id, work, "the finished model could not be fetched")
			return
		}
		total += n
		res = append(res, upFile{Name: name, Size: n})
	}
	if err := c.Wait(); err != nil || len(res) == 0 {
		why := "the 3D model could not be built"
		if ee, ok := err.(*exec.ExitError); ok && (ee.ExitCode() == 3 || ee.ExitCode() == 4) {
			why = "ODX did not make a textured model. This usually means too few photos, too little overlap, or pictures that are too alike or too blurry"
		} else if ok && ee.ExitCode() == 5 {
			why = "the model was built but its pictures could not be shrunk on the 3D computer"
			log.Printf("odx: mogrify failed for %s: %s", id, strings.TrimSpace(string(ee.Stderr)))
		}
		makeFail(id, work, why)
		return
	}

	// 5. the photos are no longer needed; the result takes their place and goes through the normal checks
	for i := range s.Files {
		os.Remove(filepath.Join(work, "f"+strconv.Itoa(i)))
	}
	for i := range res {
		os.Rename(filepath.Join(work, "r"+strconv.Itoa(i)), filepath.Join(work, "f"+strconv.Itoa(i)))
	}
	s.Files, s.Kind = res, ""
	nb, _ := json.Marshal(s)
	if err := os.WriteFile(filepath.Join(work, "session.json"), nb, 0o600); err != nil {
		makeFail(id, work, "could not store the model")
		return
	}
	makeStage(id, "Checking the model and blurring faces and number plates")
	modelProcess(id)
	makeStage(id, "")
}
