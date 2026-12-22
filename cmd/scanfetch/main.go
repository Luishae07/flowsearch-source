// scanfetch fetches robots.txt and sitemap files for the webmaster tools from inside the Swiss VPN network (systemd puts
// it there). The web server asks it over a Unix socket: GET /fetch?url=... answers with the website's status code and body.
// Only public web addresses; if the VPN is down nothing gets out, there is no other route.
package main

import (
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const agent = "Mozilla/5.0 (compatible; FlowsearchSitemapScout/1.0; +https://flowsearch.org/bots)"

// robots.txt is read under a name of its own
const robotsAgent = "Mozilla/5.0 (compatible; FlowsearchRobotsWhisperer/1.0; +https://flowsearch.org/bots)"

// and so is the robots.txt that is read for a card on /robots (asked for with &card=1)
const cardAgent = "Mozilla/5.0 (compatible; FlowsearchCardCollector/1.0; +https://flowsearch.org/bots)"

func agentFor(path string) string {
	if path == "/robots.txt" {
		return robotsAgent
	}
	return agent
}

var client = &http.Client{
	Timeout: 8 * time.Second,
	Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second, Control: func(network, addr string, c syscall.RawConn) error {
		host, port, _ := net.SplitHostPort(addr)
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || port != "80" && port != "443" {
			return errors.New("not a public web address")
		}
		return nil
	}}).DialContext},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many redirects")
		}
		req.Header.Set("User-Agent", via[0].Header.Get("User-Agent")) // the same name after a redirect
		return nil
	},
}

// Only one VPN country is up at a time: the first of the running fetches asks for the Swiss turn, the last gives it back.
var (
	turnMu   sync.Mutex
	turnConn net.Conn
	turnUses int
)

func takeTurn() error {
	turnMu.Lock()
	defer turnMu.Unlock()
	if turnUses == 0 {
		c, err := net.Dial("unix", "/media/data/mysearch/darkshots/vpn.sock")
		if err != nil {
			return err
		}
		c.SetReadDeadline(time.Now().Add(75 * time.Second))
		if _, err := c.Read(make([]byte, 3)); err != nil {
			c.Close()
			return err
		}
		turnConn = c
	}
	turnUses++
	return nil
}

func giveTurn() {
	turnMu.Lock()
	defer turnMu.Unlock()
	if turnUses--; turnUses == 0 {
		turnConn.Close()
	}
}

func main() {
	socket := flag.String("socket", "/media/data/mysearch/darkshots/scan.sock", "where the web server asks")
	flag.Parse()
	os.Remove(*socket)
	l, err := net.Listen("unix", *socket)
	if err != nil {
		log.Fatal(err)
	}
	os.Chmod(*socket, 0o660)
	log.Fatal(http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		address := r.URL.Query().Get("url")
		if !strings.HasPrefix(address, "https://") && !strings.HasPrefix(address, "http://") {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), "GET", address, nil)
		if err != nil {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}
		req.Header.Set("User-Agent", agentFor(req.URL.Path))
		if r.URL.Query().Get("card") == "1" && req.URL.Path == "/robots.txt" {
			req.Header.Set("User-Agent", cardAgent)
		}
		if err := takeTurn(); err != nil {
			http.Error(w, "the VPN is busy", http.StatusBadGateway)
			return
		}
		defer giveTurn()
		res, err := client.Do(req)
		if err != nil {
			http.Error(w, "not reachable", http.StatusBadGateway)
			return
		}
		defer res.Body.Close()
		w.Header().Set("X-Site-Status", strconv.Itoa(res.StatusCode))
		io.Copy(w, io.LimitReader(res.Body, 12<<20))
	})))
}
