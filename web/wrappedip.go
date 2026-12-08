package main

// For the Top 5 slide of /wrapped: each website's address and the country that address block is registered in (asked from
// Team Cymru's public DNS service; only website addresses are sent). Kept for a day.

import (
	"context"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type siteWhere struct {
	IP, Country, Code string
	at                time.Time
}

var (
	whereMu    sync.Mutex
	whereCache = map[string]siteWhere{}
)

var countryNames = map[string]string{"US": "United States", "DE": "Germany", "CN": "China", "RU": "Russia", "GB": "United Kingdom", "FR": "France",
	"NL": "Netherlands", "IE": "Ireland", "CA": "Canada", "JP": "Japan", "SG": "Singapore", "HK": "Hong Kong", "CH": "Switzerland", "AT": "Austria",
	"PL": "Poland", "FI": "Finland", "SE": "Sweden", "IN": "India", "AU": "Australia", "BR": "Brazil", "ES": "Spain", "IT": "Italy", "KR": "South Korea"}

func flagOf(code string) string {
	if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
		return "🌐"
	}
	return string([]rune{0x1F1E6 + rune(code[0]-'A'), 0x1F1E6 + rune(code[1]-'A')})
}

func whereIs(host string) siteWhere {
	whereMu.Lock()
	defer whereMu.Unlock()
	if v, ok := whereCache[host]; ok && time.Since(v.at) < 24*time.Hour {
		return v
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	v := siteWhere{at: time.Now()}
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
	if err != nil || len(ips) == 0 {
		ips, err = net.DefaultResolver.LookupIP(ctx, "ip4", "www."+host)
	}
	if err == nil && len(ips) > 0 && !ips[0].IsPrivate() && !ips[0].IsLoopback() {
		ip := ips[0].To4()
		v.IP = ip.String()
		name := strconv.Itoa(int(ip[3])) + "." + strconv.Itoa(int(ip[2])) + "." + strconv.Itoa(int(ip[1])) + "." + strconv.Itoa(int(ip[0])) + ".origin.asn.cymru.com"
		if txt, err := net.DefaultResolver.LookupTXT(ctx, name); err == nil && len(txt) > 0 {
			if f := strings.Split(txt[0], "|"); len(f) > 2 { // "number | block | country | registry | date"
				code := strings.TrimSpace(f[2])
				v.Code = code
				if n := countryNames[code]; n != "" {
					v.Country = flagOf(code) + " " + n
				} else if code != "" {
					v.Country = flagOf(code) + " " + code
				}
			}
		}
	}
	whereCache[host] = v
	return v
}
