// A Firefox that stays running, driven over HTTP through geckodriver.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

const ublock = "/media/data/mysearch/darkshots/addons/ublock.xpi" // uBlock Origin, from addons.mozilla.org

const consent = "/media/data/mysearch/darkshots/addons/consent.xpi" // Consent-O-Matic, from addons.mozilla.org

var ublockLists = []string{"user-filters", "ublock-filters", "ublock-badware", "ublock-privacy", "ublock-quick-fixes", "ublock-unbreak",
	"easylist", "easyprivacy", "urlhaus-1", "plowe-0", "fanboy-cookiemonster", "ublock-cookies-easylist"}

// pages must not reach this machine or the home network through the browser
const pac = `function FindProxyForURL(url, host) {
  var ip = dnsResolve(host) || "";
  if (isPlainHostName(host) || host.indexOf(":") >= 0 || /^(127\.|10\.|0\.|192\.168\.|169\.254\.|172\.(1[6-9]|2[0-9]|3[01])\.)/.test(ip) || ip == "")
    return "PROXY 127.0.0.1:9";
  return "DIRECT";
}`

func say(format string, a ...any) { fmt.Fprintf(os.Stderr, format+"\n", a...) }

// step writes down how long a step took; gives back the time for the next one.
func step(name string, since time.Time) time.Time {
	now := time.Now()
	say("step %s: %.1f s", name, now.Sub(since).Seconds())
	return now
}

// ublockSettings turns the cookie-notice lists on, through Firefox's managed storage in the browser's throwaway home.
func ublockSettings() error {
	folder := os.Getenv("HOME") + "/.mozilla/managed-storage"
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	lists := []string{}
	for _, l := range ublockLists {
		// grading counts what is blocked, so without the extra cookie-notice lists
		if !(grade && strings.Contains(l, "cookie")) {
			lists = append(lists, l)
		}
	}
	data, _ := json.Marshal(map[string]any{"name": "uBlock0@raymondhill.net", "description": "darkshot", "type": "storage",
		"data": map[string]any{"toOverwrite": map[string]any{"filterLists": lists}}})
	return os.WriteFile(folder+"/uBlock0@raymondhill.net.json", data, 0o644)
}

// saysYes makes a copy of Consent-O-Matic whose choices all start as "yes" (its own start as "no").
func saysYes() (string, error) {
	from, err := zip.OpenReader(consent)
	if err != nil {
		return "", err
	}
	defer from.Close()
	path := os.Getenv("HOME") + "/consent-yes.xpi"
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer out.Close()
	to, changed := zip.NewWriter(out), 0
	for _, f := range from.File {
		r, err := f.Open()
		if err != nil {
			return "", err
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return "", err
		}
		const no, yes = "{A:!1,B:!1,D:!1,E:!1,F:!1,X:!1}", "{A:!0,B:!0,D:!0,E:!0,F:!0,X:!0}"
		changed += bytes.Count(data, []byte(no))
		w, err := to.Create(f.Name)
		if err != nil {
			return "", err
		}
		if _, err := w.Write(bytes.ReplaceAll(data, []byte(no), []byte(yes))); err != nil {
			return "", err
		}
	}
	if changed == 0 {
		return "", fmt.Errorf("Consent-O-Matic's choices were not found (a new version?)")
	}
	return path, to.Close()
}

// browser: sites are kept apart (first-party isolation, no service workers, cookies removed after each page), and it is
// replaced by a fresh one after most pages or any failure.
type browser struct {
	driver  *exec.Cmd
	base    string
	session string
	used    int
}

var fox browser

var driving = &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{Proxy: nil}}

const most = 25

func (b *browser) wd(method, path string, body any) (json.RawMessage, error) {
	var send io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		send = bytes.NewReader(data)
	}
	r, err := http.NewRequest(method, b.base+path, send)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	answer, err := driving.Do(r)
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()
	data, err := io.ReadAll(answer.Body)
	if err != nil {
		return nil, err
	}
	if answer.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP error %d: %.400s", answer.StatusCode, data)
	}
	var v struct {
		Value json.RawMessage `json:"value"`
	}
	err = json.Unmarshal(data, &v)
	return v.Value, err
}

func (b *browser) text(method, path string, body any) (string, error) {
	v, err := b.wd(method, path, body)
	if err != nil {
		return "", err
	}
	var s string
	err = json.Unmarshal(v, &s)
	return s, err
}

// run a script in the current tab; into receives what it returns.
func (b *browser) run(s string, into any, script string, args ...any) error {
	if args == nil {
		args = []any{}
	}
	v, err := b.wd("POST", s+"/execute/sync", map[string]any{"script": script, "args": args})
	if err != nil || into == nil {
		return err
	}
	return json.Unmarshal(v, into)
}

func (b *browser) start() (string, error) {
	if b.session != "" && (b.used < most || grade && b.used < most*6) {
		return "/session/" + b.session, nil
	}
	b.close()
	s, err := b.fresh()
	if err != nil {
		b.close()
	}
	return s, err
}

func (b *browser) fresh() (string, error) {
	if err := ublockSettings(); err != nil {
		return "", err
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	args := []string{"--port", fmt.Sprint(port)}
	if grade { // grading looks into the browser itself to see what uBlock stopped, which Firefox only allows when asked for
		args = append(args, "--allow-system-access")
	}
	driver := exec.Command("geckodriver", args...)
	if err := driver.Start(); err != nil {
		return "", err
	}
	b.driver, b.base = driver, fmt.Sprintf("http://127.0.0.1:%d", port)
	for range 100 {
		if _, err := b.wd("GET", "/status", nil); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	prefs := map[string]any{"intl.accept_languages": languages, "layout.css.prefers-color-scheme.content-override": 0, "general.useragent.override": agent,
		"network.proxy.type": 2, "network.proxy.autoconfig_url": "data:application/x-ns-proxy-autoconfig," + url.PathEscape(pac),
		"network.proxy.allow_hijacking_localhost": true, "media.autoplay.default": 5, "media.volume_scale": "0.0",
		"browser.download.folderList": 2, "media.peerconnection.enabled": false,
		"privacy.firstparty.isolate": true, "dom.serviceWorkers.enabled": false, "image.jxl.enabled": true}
	// Mozilla's own current Firefox when it is there (it opens JPEG XL, which the long-term release does not), else Debian's
	binary := "/media/data/firefox/firefox/firefox"
	if _, err := os.Stat(binary); err != nil {
		binary = "/usr/lib/firefox-esr/firefox-esr"
	}
	v, err := b.wd("POST", "/session", map[string]any{"capabilities": map[string]any{"alwaysMatch": map[string]any{"pageLoadStrategy": "none",
		"moz:firefoxOptions": map[string]any{"binary": binary, "args": []string{"-headless", "--width=1280", "--height=800"}, "prefs": prefs}}}})
	if err != nil {
		return "", err
	}
	var session struct {
		ID string `json:"sessionId"`
	}
	if err := json.Unmarshal(v, &session); err != nil || session.ID == "" {
		return "", fmt.Errorf("no browser session")
	}
	b.session = session.ID
	s := "/session/" + b.session
	if _, err := b.wd("POST", s+"/timeouts", map[string]any{"pageLoad": 25000, "script": 10000}); err != nil {
		return "", err
	}
	addon, err := b.text("POST", s+"/moz/addon/install", map[string]any{"path": ublock, "temporary": false})
	if err != nil {
		return "", err
	}
	say("add-on: %s", addon)
	// Consent-O-Matic answers cookie banners: "no" for screenshots, "yes" for the privacy grades
	answerer := map[string]any{"path": consent, "temporary": false}
	if grade {
		path, err := saysYes()
		if err != nil {
			return "", err
		}
		answerer = map[string]any{"path": path, "temporary": true} // the changed copy is not signed
	}
	if addon, err = b.text("POST", s+"/moz/addon/install", answerer); err != nil {
		return "", err
	}
	say("add-on: %s", addon)
	if grade { // a fresh browser: uBlock first has to load its lists
		time.Sleep(8 * time.Second)
		if err := chrome(s, nil, watchJS); err != nil { // from now on every request uBlock stops is written down
			return "", err
		}
	} else {
		time.Sleep(3 * time.Second)
	}
	b.used = 0
	return s, nil
}

func (b *browser) close() {
	if b.session != "" {
		b.wd("DELETE", "/session/"+b.session, nil)
	}
	if b.driver != nil {
		b.driver.Process.Kill()
		b.driver.Wait()
	}
	b.driver, b.session = nil, ""
}

// newTab opens a tab and makes it the current one.
func (b *browser) newTab(s string) (string, error) {
	v, err := b.wd("POST", s+"/window/new", map[string]any{"type": "tab"})
	if err != nil {
		return "", err
	}
	var tab struct {
		Handle string `json:"handle"`
	}
	if err := json.Unmarshal(v, &tab); err != nil {
		return "", err
	}
	return tab.Handle, b.use(s, tab.Handle)
}

func (b *browser) use(s, tab string) error {
	_, err := b.wd("POST", s+"/window", map[string]any{"handle": tab})
	return err
}

// drop removes the cookies and closes the current tab.
func (b *browser) drop(s string) error {
	if _, err := b.wd("DELETE", s+"/cookie", nil); err != nil {
		return err
	}
	_, err := b.wd("DELETE", s+"/window", nil)
	return err
}
