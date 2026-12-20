// The worker: each <job>.url in the queue gets a <job>.png or a <job>.err. Never two pages of one website side by
// side. One caged browser (darkshot.sh --serve) stays running.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const (
	patience = 240 * time.Second // how long the web server waits for a picture
	tabs     = 5                 // pages loaded side by side in the one browser window, each of another website
	shots    = "/media/data/mysearch/darkshots"
)

type cage struct {
	in   io.WriteCloser
	raw  *os.File
	out  *bufio.Reader
	cmd  *exec.Cmd
	done chan struct{}
}

type crew struct {
	here, place, queue, unit, last string
	cage                           *cage
}

func run(limit time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Output()
}

func here() string {
	exe, err := os.Executable()
	if err != nil {
		say("%v", err)
		os.Exit(1)
	}
	return filepath.Dir(exe)
}

// turn waits for the one VPN tunnel; the returned function gives it back.
func turn() (func(), error) {
	lock, err := os.OpenFile("/run/flowsearch-vpn.lock", os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, err
	}
	return func() { lock.Close() }, nil
}

// myTurn: only one country's tunnel is up at a time: wait for the turn and switch to this worker's country.
func (c *crew) myTurn() func() {
	release, err := turn()
	if err != nil {
		say("vpn lock: %v", err)
		os.Exit(1)
	}
	run(40*time.Second, filepath.Join(c.here, "vpn.sh"), c.args()...)
	return release
}

func (c *crew) args() []string {
	if c.place == "" {
		return nil
	}
	return []string{c.place}
}

func (c *crew) stop() {
	run(60*time.Second, "systemctl", "stop", c.unit)
	if c.cage != nil {
		c.cage.cmd.Process.Kill()
		<-c.cage.done
		c.cage.in.Close()
		c.cage.raw.Close()
	}
	c.cage = nil
}

func (c *crew) running() bool {
	if c.cage == nil {
		return false
	}
	select {
	case <-c.cage.done:
		return false
	default:
		return true
	}
}

// noteExit writes down the address the browser comes out with (the VPN's), for flowsearch.org/bots.
func (c *crew) noteExit() {
	ns, name := "darkshot", "us"
	switch c.place {
	case "de":
		ns, name = "darkshot_ch", "ch"
	case "grade-eu":
		ns, name = "darkshot_eu", "eu"
	}
	var args []string
	if name != "us" {
		args = []string{c.place}
	}
	if _, err := run(30*time.Second, filepath.Join(c.here, "vpn.sh"), args...); err != nil {
		say("could not look up the VPN address: %v", err)
		return
	}
	trace, err := run(25*time.Second, "ip", "netns", "exec", ns, "curl", "-4", "-s", "-m", "15", "--resolve", "www.cloudflare.com:443:104.16.123.96",
		"https://www.cloudflare.com/cdn-cgi/trace")
	found := map[string]string{}
	for _, line := range strings.Fields(string(trace)) {
		if k, v, ok := strings.Cut(line, "="); ok {
			found[k] = v
		}
	}
	if found["ip"] == "" {
		if err != nil {
			say("could not look up the VPN address: %v", err)
		}
		return
	}
	os.WriteFile(shots+"/exit-"+name+".txt", []byte(found["ip"]+" "+found["loc"]), 0o644)
	// and the history, for the "was it us?" box: every address with the first and last time it was ours
	path, now := shots+"/exits.json", time.Now().Unix()
	past := map[string]map[string]int64{}
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &past) != nil {
		past = map[string]map[string]int64{}
	}
	if past[found["ip"]] == nil {
		past[found["ip"]] = map[string]int64{"first": now}
	}
	past[found["ip"]]["last"] = now
	data, _ := json.Marshal(past)
	suffix := c.place
	if suffix == "" {
		suffix = "us"
	}
	if os.WriteFile(path+"."+suffix, data, 0o644) == nil {
		os.Rename(path+"."+suffix, path)
	}
}

// wake starts the lasting browser if it is not running, and waits until it says it is ready.
func (c *crew) wake() error {
	if c.running() {
		return nil
	}
	if c.cage != nil {
		c.stop()
	}
	started := time.Now()
	c.noteExit()
	cmd := exec.Command(filepath.Join(c.here, "darkshot.sh"), append([]string{"--serve"}, c.args()...)...)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd.Stdout = w
	err = cmd.Start()
	w.Close()
	if err != nil {
		r.Close()
		return err
	}
	c.cage = &cage{in: in, raw: r, out: bufio.NewReader(r), cmd: cmd, done: make(chan struct{})}
	go func(done chan struct{}) { cmd.Wait(); close(done) }(c.cage.done)
	r.SetReadDeadline(time.Now().Add(90 * time.Second))
	if line, _ := c.cage.out.ReadString('\n'); line != "READY\n" {
		c.stop()
		return errors.New("the browser did not start")
	}
	fmt.Printf("browser started in %.1f s\n", time.Since(started).Seconds())
	return nil
}

// ask gets the pages from the lasting browser, side by side.
func (c *crew) ask(urls []string) []answer {
	results := make([]answer, 0, len(urls))
	err := c.wake()
	if err == nil {
		err = func() error {
			c.cage.raw.SetReadDeadline(time.Now().Add(150 * time.Second))
			if _, err := io.WriteString(c.cage.in, strings.Join(urls, " ")+"\n"); err != nil {
				return err
			}
			for range urls {
				head, err := c.cage.out.ReadString('\n')
				if errors.Is(err, os.ErrDeadlineExceeded) {
					return errors.New("took too long")
				} else if err != nil {
					return errors.New("the browser cage ended")
				}
				head = strings.TrimSuffix(head, "\n")
				if why, ok := strings.CutPrefix(head, "ERR "); ok {
					results = append(results, answer{err: errors.New(why)})
					continue
				}
				size, err := strconv.Atoi(strings.TrimPrefix(head, "OK "))
				if err != nil || size < 0 || size > 64<<20 {
					return fmt.Errorf("odd answer from the browser cage")
				}
				data := make([]byte, size)
				if _, err := io.ReadFull(c.cage.out, data); err != nil {
					return errors.New("the browser cage ended")
				}
				results = append(results, answer{data: data})
			}
			return nil
		}()
		if err != nil {
			c.stop()
		}
	}
	for len(results) < len(urls) {
		results = append(results, answer{err: err})
	}
	return results
}

func hostOf(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	host := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' {
			return r
		}
		return -1
	}, strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."))
	return strings.Trim(host, ".")
}

// waiting lists the open jobs: the ones named "0-…" first (a person is waiting), then the oldest.
func (c *crew) waiting() []string {
	entries, err := os.ReadDir(c.queue)
	if err != nil {
		return nil
	}
	type job struct {
		path  string
		age   time.Duration
		first bool
	}
	var jobs []job
	for _, e := range entries {
		path := filepath.Join(c.queue, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		age := time.Since(info.ModTime())
		if age > patience {
			os.Remove(path) // nobody waits for it any more
			continue
		}
		if base, ok := strings.CutSuffix(path, ".url"); ok && !exists(base+".png") && !exists(base+".err") {
			jobs = append(jobs, job{path, age, strings.HasPrefix(e.Name(), "0-")})
		}
	}
	slices.SortFunc(jobs, func(a, b job) int {
		if a.first != b.first {
			if a.first {
				return -1
			}
			return 1
		}
		return int(b.age - a.age)
	})
	var paths []string
	for _, j := range jobs {
		paths = append(paths, j.path)
	}
	return paths
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

// open: a job nobody has answered yet and somebody still waits for.
func open(job string) bool {
	info, err := os.Stat(job)
	base := strings.TrimSuffix(job, ".url")
	return err == nil && time.Since(info.ModTime()) < patience && !exists(base+".png") && !exists(base+".err")
}

func worker(args []string) {
	c := &crew{here: here()}
	if len(args) == 1 && (args[0] == "de" || args[0] == "grade" || args[0] == "grade-eu") {
		c.place = args[0] // their own queue and browser
	}
	suffix := ""
	if c.place != "" {
		suffix = "-" + c.place
	}
	c.queue = shots + "/queue" + suffix
	c.unit = "darkshot-browser" + suffix + ".service"
	c.last = shots + "/last"
	if c.place == "grade-eu" {
		c.last += "-eu" // US and EU look at a site together
	}
	os.MkdirAll(c.queue, 0o755)
	os.MkdirAll(c.last, 0o755)
	release := c.myTurn()
	c.noteExit()
	release()
	idle, limit := 120*time.Second, tabs
	if strings.HasPrefix(c.place, "grade") {
		idle, limit = 600*time.Second, 10
	}
	used, tried := time.Now(), time.Time{}
	for {
		// the main browser always runs: started again after its hour or a failure, not only when a picture is asked for
		if c.place == "" && !c.running() && time.Since(tried) > time.Minute {
			tried = time.Now()
			release := c.myTurn()
			if err := c.wake(); err != nil {
				fmt.Println("browser:", err)
			}
			release()
		}
		if c.place != "" && c.cage != nil && time.Since(used) > idle {
			c.stop() // an idle browser gives its memory back
		}
		if len(c.waiting()) > 0 {
			used = time.Now()
			time.Sleep(200 * time.Millisecond) // a moment, so that pages asked for together go together
		}
		var jobs, urls []string
		hosts := map[string]bool{}
		for _, job := range c.waiting() {
			data, err := os.ReadFile(job)
			if err != nil {
				continue
			}
			u := strings.TrimSpace(string(data))
			host := hostOf(u)
			if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") || strings.IndexFunc(u, unicode.IsSpace) >= 0 || host == "" || hosts[host] {
				continue
			}
			hosts[host] = true
			os.WriteFile(filepath.Join(c.last, host), nil, 0o644)
			jobs, urls = append(jobs, job), append(urls, u)
			if len(jobs) == limit {
				break
			}
		}
		// somebody is waiting for a "0-…" one: those alone, so that the batch is as quick as its slowest page
		someone := func(job string) bool { return strings.HasPrefix(filepath.Base(job), "0-") }
		if slices.ContainsFunc(jobs, someone) {
			n := 0
			for i, job := range jobs {
				if someone(job) {
					jobs[n], urls[n], n = job, urls[i], n+1
				}
			}
			jobs, urls = jobs[:n], urls[:n]
		}
		// while a person waits at another worker, the background jobs here leave the tunnel to them
		if len(jobs) > 0 && !someone(jobs[0]) {
			if urgent, _ := filepath.Glob(shots + "/queue*/0-*.url"); slices.ContainsFunc(urgent, open) {
				jobs = nil
			}
		}
		if len(jobs) > 0 {
			started := time.Now()
			release := c.myTurn()
			step("waiting for the VPN", started)
			results := c.ask(urls)
			release()
			for i, r := range results {
				base := strings.TrimSuffix(jobs[i], ".url")
				var err error
				if r.err == nil {
					if err = os.WriteFile(base+".png.new", r.data, 0o644); err == nil {
						err = os.Rename(base+".png.new", base+".png")
					}
					fmt.Printf("picture of %s in %.1f s (%d tabs)\n", hostOf(urls[i]), time.Since(started).Seconds(), len(jobs))
				} else {
					why := []rune(r.err.Error())
					err = os.WriteFile(base+".err", []byte(string(why[:min(len(why), 300)])), 0o644)
					fmt.Printf("none of %s: %.200s\n", hostOf(urls[i]), r.err)
				}
				if err != nil {
					fmt.Printf("could not store %s: %v\n", hostOf(urls[i]), err)
				}
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// vpnswitch is for the sandboxed robots.txt/sitemap fetcher (cmd/scanfetch), which may not switch tunnels itself:
// connect to the socket, wait for "ok" (the Swiss tunnel is up and it is your turn), keep the connection while fetching.
func vpnswitch() {
	socket, dir := shots+"/vpn.sock", here()
	os.Remove(socket)
	server, err := net.Listen("unix", socket)
	if err != nil {
		say("%v", err)
		os.Exit(1)
	}
	os.Chmod(socket, 0o660)
	for {
		conn, err := server.Accept()
		if err != nil {
			say("%v", err)
			os.Exit(1)
		}
		go func() {
			defer conn.Close()
			release, err := turn()
			if err != nil {
				say("vpn lock: %v", err)
				return
			}
			defer release()
			run(40*time.Second, filepath.Join(dir, "vpn.sh"), "de")
			conn.SetDeadline(time.Now().Add(30 * time.Second)) // nobody holds the turn longer than this
			if _, err := conn.Write([]byte("ok\n")); err == nil {
				conn.Read(make([]byte, 1))
			}
		}()
	}
}
