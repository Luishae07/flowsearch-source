// vmfetch makes the price list for cloud.flowsearch.org: the virtual machines of several clouds in ONE format, from open data with no key.
//
//	AWS, Azure, Google Cloud: the open instance datasets of Vantage (https://instances.vantage.sh, MIT licence; on-demand Linux prices per hour)
//	Linode (Akamai):          https://api.linode.com/v4/linode/types   (public)
//	Vultr:                    https://api.vultr.com/v2/plans           (public)
//
//	go run ./cmd/vmfetch -out /srv/uploads/flowsites/cloud/data/vms.json
//
// Output: {"at":"...","eur_per_usd":0.86,"vms":[{"p":provider,"n":name,"c":vCPUs,"m":RAM in GB,"d":disk in GB,"u":USD per month (730 hours),"g":GPUs,"k":kind,"r":region}]}
// The three big clouds are priced in Frankfurt (AWS eu-central-1, GCP europe-west3, Azure germany-west-central or west Europe); Linode and Vultr have one world price.
// The big files are streamed straight into the parser, so the tool never holds them in memory.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type vm struct {
	P string  `json:"p"`
	N string  `json:"n"`
	C float64 `json:"c"`
	M float64 `json:"m"`
	D float64 `json:"d,omitempty"`
	U float64 `json:"u"`
	G int     `json:"g,omitempty"`
	K string  `json:"k,omitempty"`
	R string  `json:"r,omitempty"`
}

const hours = 730.0

var client = &http.Client{Timeout: 15 * time.Minute}

func get(url string) (*http.Response, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "flowsearch-cloud (open source search engine)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return resp, nil
}

func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	}
	return 0
}

// vantage streams one of Vantage's big arrays and keeps the on-demand Linux price of the first region in want that has one
func vantage(url, provider string, want []string) ([]vm, error) {
	resp, err := get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	dec := json.NewDecoder(resp.Body)
	if _, err := dec.Token(); err != nil { // [
		return nil, err
	}
	var out []vm
	for dec.More() {
		var e struct {
			InstanceType string          `json:"instance_type"`
			PrettyName   string          `json:"pretty_name"`
			Family       string          `json:"family"`
			Category     string          `json:"category"`
			VCPU1        any             `json:"vCPU"`
			VCPU2        any             `json:"vcpu"`
			Memory       any             `json:"memory"`
			Size         any             `json:"size"`
			GPU          any             `json:"GPU"`
			Pricing      json.RawMessage `json:"pricing"`
		}
		if err := dec.Decode(&e); err != nil {
			return out, err
		}
		var pr map[string]struct {
			Linux struct {
				Ondemand any `json:"ondemand"`
			} `json:"linux"`
		}
		if json.Unmarshal(e.Pricing, &pr) != nil {
			continue
		}
		var price float64
		var region string
		for _, r := range want {
			if p, ok := pr[r]; ok {
				if v := num(p.Linux.Ondemand); v > 0 {
					price, region = v, r
					break
				}
			}
		}
		name := e.InstanceType
		if name == "" {
			name = e.PrettyName
		}
		c := num(e.VCPU1)
		if c == 0 {
			c = num(e.VCPU2)
		}
		if price == 0 || c == 0 || num(e.Memory) == 0 || name == "" {
			continue
		}
		kind := e.Family
		if kind == "" {
			kind = e.Category
		}
		out = append(out, vm{P: provider, N: name, C: c, M: num(e.Memory), D: num(e.Size), U: price * hours, G: int(num(e.GPU)), K: kind, R: region})
	}
	return out, nil
}

func linode() ([]vm, error) {
	resp, err := get("https://api.linode.com/v4/linode/types?page_size=500")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var d struct {
		Data []struct {
			Label  string  `json:"label"`
			Class  string  `json:"class"`
			VCPUs  float64 `json:"vcpus"`
			Memory float64 `json:"memory"`
			Disk   float64 `json:"disk"`
			GPUs   int     `json:"gpus"`
			Price  struct {
				Monthly float64 `json:"monthly"`
			} `json:"price"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 20<<20)).Decode(&d); err != nil {
		return nil, err
	}
	var out []vm
	for _, t := range d.Data {
		if t.Price.Monthly > 0 && t.VCPUs > 0 {
			out = append(out, vm{P: "Linode", N: t.Label, C: t.VCPUs, M: t.Memory / 1024, D: t.Disk / 1024, U: t.Price.Monthly, G: t.GPUs, K: t.Class, R: "any"})
		}
	}
	return out, nil
}

func vultr() ([]vm, error) {
	resp, err := get("https://api.vultr.com/v2/plans?per_page=500&type=all")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var d struct {
		Plans []struct {
			ID    string  `json:"id"`
			VCPU  float64 `json:"vcpu_count"`
			RAM   float64 `json:"ram"`
			Disk  float64 `json:"disk"`
			Cost  float64 `json:"monthly_cost"`
			Type  string  `json:"type"`
			Brand string  `json:"gpu_brand"`
		} `json:"plans"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 20<<20)).Decode(&d); err != nil {
		return nil, err
	}
	var out []vm
	for _, p := range d.Plans {
		if p.Cost > 0 && p.VCPU > 0 && p.RAM > 0 {
			g := 0
			if p.Brand != "" && p.Brand != "none" {
				g = 1
			}
			out = append(out, vm{P: "Vultr", N: p.ID, C: p.VCPU, M: p.RAM / 1024, D: p.Disk, U: p.Cost, G: g, K: p.Type, R: "any"})
		}
	}
	return out, nil
}

func main() {
	out := flag.String("out", "vms.json", "the file to write")
	flag.Parse()
	var all []vm
	add := func(name string, f func() ([]vm, error)) {
		start := time.Now()
		v, err := f()
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v (kept %d entries)\n", name, err, len(v))
		}
		fmt.Printf("%-7s %5d machines in %.0fs\n", name, len(v), time.Since(start).Seconds())
		all = append(all, v...)
	}
	add("Linode", linode)
	add("Vultr", vultr)
	add("GCP", func() ([]vm, error) {
		return vantage("https://instances.vantage.sh/gcp/instances.json", "Google Cloud", []string{"europe-west3", "europe-west4"})
	})
	add("Azure", func() ([]vm, error) {
		return vantage("https://instances.vantage.sh/azure/instances.json", "Azure", []string{"germany-west-central", "europe-west", "europe-north"})
	})
	add("AWS", func() ([]vm, error) {
		return vantage("https://instances.vantage.sh/instances.json", "AWS", []string{"eu-central-1", "eu-west-1"})
	})
	if len(all) < 50 {
		fmt.Fprintln(os.Stderr, "too few machines; nothing written")
		os.Exit(1)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].U < all[j].U })
	rate := 0.0
	if resp, err := get("https://api.frankfurter.app/latest?from=USD&to=EUR"); err == nil {
		var r struct {
			Rates map[string]float64 `json:"rates"`
		}
		json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r)
		resp.Body.Close()
		rate = r.Rates["EUR"]
	}
	for i := range all { // two decimals are enough
		all[i].U = float64(int64(all[i].U*100+0.5)) / 100
		all[i].M = float64(int64(all[i].M*100+0.5)) / 100
	}
	b, _ := json.Marshal(map[string]any{"at": time.Now().UTC().Format(time.RFC3339), "eur_per_usd": rate, "vms": all})
	tmp := *out + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Rename(tmp, *out)
	fmt.Printf("wrote %s: %d machines, %.1f MB, 1 USD = %.4f EUR\n", *out, len(all), float64(len(b))/1e6, rate)
}
