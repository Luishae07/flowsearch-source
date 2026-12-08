package main

// Our own "ipinfo": where an IP address is, and whose network it belongs to, answered from files on this machine. No outside service is asked.
// The data is DB-IP's free Lite databases (City Lite and ASN Lite, CC BY 4.0, https://db-ip.com), kept as gzip CSV files in /media/data/mysearch/geoip/:
//   dbip-YYYY-MM.csv.gz       start,end,continent,country,region,city,latitude,longitude
//   dbip-asn-YYYY-MM.csv.gz   start,end,asn,organisation
// The newest files are read at start (a few seconds, in the background) into compact arrays; a lookup is a binary search. IPv4 only for now.
// Once a month (the files appear on db-ip.com in the first days of a month) the new files are downloaded and swapped in.
//   GET /api/v1/ip?ip=1.2.3.4   (without ip: the address of the caller, which is never stored)

import (
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var geoipDir = fsData + "/geoip"

type ipLoc struct {
	IP        string  `json:"ip"`
	Continent string  `json:"continent,omitempty"`
	Country   string  `json:"country,omitempty"`
	Region    string  `json:"region,omitempty"`
	City      string  `json:"city,omitempty"`
	Loc       string  `json:"loc,omitempty"`
	Lat       float64 `json:"latitude"`
	Lon       float64 `json:"longitude"`
	ASN       string  `json:"asn,omitempty"`
	Org       string  `json:"org,omitempty"`
	CDN       bool    `json:"cdn"`
	Source    string  `json:"source"`
}

type ipTables struct {
	starts, ends []uint32
	lat, lon     []int32 // degrees * 10000
	cont, cc     []uint16
	region, city []uint32
	strs         []string

	aStart, aEnd, aNum, aOrg []uint32
	built                    string
}

var (
	ipDB     atomic.Pointer[ipTables]
	ipLoadMu sync.Mutex
)

func cc16(s string) uint16 {
	if len(s) != 2 {
		return 0
	}
	return uint16(s[0])<<8 | uint16(s[1])
}
func cc2(v uint16) string {
	if v == 0 {
		return ""
	}
	return string([]byte{byte(v >> 8), byte(v)})
}

func v4(s string) (uint32, bool) {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.Is4() {
		return 0, false
	}
	b := a.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]), true
}

func newestFile(pattern string) string {
	m, _ := filepath.Glob(filepath.Join(geoipDir, pattern))
	sort.Strings(m)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1]
}

func csvOpen(path string) (*csv.Reader, func(), error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	zr, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	r := csv.NewReader(zr)
	r.FieldsPerRecord = -1
	r.ReuseRecord = true
	return r, func() { zr.Close(); f.Close() }, nil
}

func geoipLoad() error {
	ipLoadMu.Lock()
	defer ipLoadMu.Unlock()
	cityFile, asnFile := newestFile("dbip-2*.csv.gz"), newestFile("dbip-asn-*.csv.gz")
	if cityFile == "" {
		return fmt.Errorf("no city database in %s", geoipDir)
	}
	t0 := time.Now()
	t := &ipTables{built: filepath.Base(cityFile)}
	idx := map[string]uint32{"": 0}
	t.strs = []string{""}
	intern := func(s string) uint32 {
		if i, ok := idx[s]; ok {
			return i
		}
		i := uint32(len(t.strs))
		t.strs = append(t.strs, strings.Clone(s))
		idx[t.strs[i]] = i
		return i
	}
	r, closeFn, err := csvOpen(cityFile)
	if err != nil {
		return err
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(rec) < 8 || strings.Contains(rec[0], ":") {
			continue
		}
		s, ok1 := v4(rec[0])
		e, ok2 := v4(rec[1])
		if !ok1 || !ok2 {
			continue
		}
		la, _ := strconv.ParseFloat(rec[6], 64)
		lo, _ := strconv.ParseFloat(rec[7], 64)
		t.starts = append(t.starts, s)
		t.ends = append(t.ends, e)
		t.lat = append(t.lat, int32(la*10000))
		t.lon = append(t.lon, int32(lo*10000))
		t.cont = append(t.cont, cc16(rec[2]))
		t.cc = append(t.cc, cc16(rec[3]))
		t.region = append(t.region, intern(rec[4]))
		t.city = append(t.city, intern(rec[5]))
	}
	closeFn()
	if asnFile != "" {
		if r, closeFn, err := csvOpen(asnFile); err == nil {
			for {
				rec, err := r.Read()
				if err == io.EOF {
					break
				}
				if err != nil || len(rec) < 4 || strings.Contains(rec[0], ":") {
					continue
				}
				s, ok1 := v4(rec[0])
				e, ok2 := v4(rec[1])
				n, _ := strconv.ParseUint(rec[2], 10, 32)
				if !ok1 || !ok2 {
					continue
				}
				t.aStart = append(t.aStart, s)
				t.aEnd = append(t.aEnd, e)
				t.aNum = append(t.aNum, uint32(n))
				t.aOrg = append(t.aOrg, intern(rec[3]))
			}
			closeFn()
		}
	}
	ipDB.Store(t)
	log.Printf("geoip: %d IPv4 ranges and %d networks loaded from %s in %s", len(t.starts), len(t.aStart), t.built, time.Since(t0).Round(time.Second))
	return nil
}

var cdnNames = []string{"cloudflare", "fastly", "akamai", "cloudfront", "amazon cloudfront", "incapsula", "imperva", "sucuri", "bunny", "stackpath", "edgecast", "limelight"}

// ipLookup: the place and network of an IPv4 address. ok is false while the database is still loading or when the address is private or not found.
func ipLookup(ipStr string) (ipLoc, bool) {
	t := ipDB.Load()
	a, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if t == nil || err != nil || !a.Is4() || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() || a.IsMulticast() || a.IsUnspecified() {
		return ipLoc{}, false
	}
	b := a.As4()
	x := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	i := sort.Search(len(t.starts), func(i int) bool { return t.starts[i] > x }) - 1
	if i < 0 || x > t.ends[i] {
		return ipLoc{}, false
	}
	out := ipLoc{IP: a.String(), Continent: cc2(t.cont[i]), Country: cc2(t.cc[i]), Region: t.strs[t.region[i]], City: t.strs[t.city[i]],
		Lat: float64(t.lat[i]) / 10000, Lon: float64(t.lon[i]) / 10000, Source: "DB-IP " + strings.TrimSuffix(strings.TrimPrefix(t.built, "dbip-"), ".csv.gz")}
	if out.Country == "ZZ" || (out.Lat == 0 && out.Lon == 0 && out.City == "") {
		return ipLoc{}, false
	}
	out.Loc = fmt.Sprintf("%.4f,%.4f", out.Lat, out.Lon)
	j := sort.Search(len(t.aStart), func(i int) bool { return t.aStart[i] > x }) - 1
	if j >= 0 && x <= t.aEnd[j] {
		out.ASN = "AS" + strconv.FormatUint(uint64(t.aNum[j]), 10)
		out.Org = out.ASN + " " + t.strs[t.aOrg[j]]
		lo := strings.ToLower(t.strs[t.aOrg[j]])
		for _, w := range cdnNames {
			if strings.Contains(lo, w) {
				out.CDN = true
			}
		}
	}
	return out, true
}

// GET /api/v1/ip
func apiIPV1(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("ip"))
	if q == "" {
		q = clientIP(r)
	}
	if ipDB.Load() == nil {
		apiErr(w, http.StatusServiceUnavailable, "loading", "The location data is still loading. Try again in a minute.")
		return
	}
	a, err := netip.ParseAddr(q)
	if err != nil {
		if ips, e := net.LookupIP(q); e == nil { // a host name is accepted too
			for _, ip := range ips {
				if ip.To4() != nil {
					a, err = netip.ParseAddr(ip.String())
					break
				}
			}
		}
	}
	if err != nil || !a.IsValid() {
		apiErr(w, http.StatusBadRequest, "bad_parameter", "The parameter ip must be an IPv4 address or a host name.")
		return
	}
	if !a.Is4() {
		apiErr(w, http.StatusBadRequest, "bad_parameter", "Only IPv4 addresses are known so far.")
		return
	}
	loc, ok := ipLookup(a.String())
	if !ok {
		apiOut(w, r, 300, map[string]any{"ip": a.String(), "found": false})
		return
	}
	w.Header().Set("X-Attribution", "IP geolocation by DB-IP (https://db-ip.com), CC BY 4.0")
	apiOut(w, r, 3600, loc)
}

// once a month: the files of the new month are downloaded (they appear on db-ip.com in the first days) and swapped in
func geoipLoop() {
	if err := geoipLoad(); err != nil {
		log.Printf("geoip: %v", err)
	}
	for {
		time.Sleep(6 * time.Hour)
		ym := time.Now().Format("2006-01")
		have := filepath.Join(geoipDir, "dbip-"+ym+".csv.gz")
		if _, err := os.Stat(have); err == nil {
			continue
		}
		okAll := true
		for _, f := range [][2]string{{"dbip-city-lite-" + ym + ".csv.gz", "dbip-" + ym + ".csv.gz"}, {"dbip-asn-lite-" + ym + ".csv.gz", "dbip-asn-" + ym + ".csv.gz"}} {
			if err := geoipFetch("https://download.db-ip.com/free/"+f[0], filepath.Join(geoipDir, f[1])); err != nil {
				okAll = false
				break
			}
		}
		if okAll {
			if err := geoipLoad(); err == nil {
				log.Printf("geoip: the database of %s is in use", ym)
			}
		}
	}
}

func geoipFetch(url, dst string) error {
	resp, err := (&http.Client{Timeout: 10 * time.Minute}).Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, resp.Body)
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func init() { go geoipLoop() }
