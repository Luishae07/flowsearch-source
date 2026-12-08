// pkgfetch searches the npm, crates.io (Rust) and PyPI (Python) registries for chosen keywords and appends what it finds to
// packages.jsonl (the file the Packages tab reads). Each keyword is saved as soon as its results are in. A package that is already
// in the file gets a new line only when its version changed.
//
//	pkgfetch [-file packages.jsonl] [-pages 2] keyword [keyword ...]
//	pkgfetch -words keywords.txt            (one keyword per line)
//
// npm and crates.io have a search of their own. PyPI has none, so pkgfetch reads PyPI's list of all package names once, keeps the
// names that contain the keyword (the most downloaded first, using the public top-packages list) and asks PyPI for each one.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type line struct {
	U    string `json:"u"`
	T    string `json:"t"`
	D    string `json:"d"`
	V    string `json:"v"`
	Reg  string `json:"reg"`
	Dl   int64  `json:"dl,omitempty"`
	Date string `json:"date,omitempty"`
}

var client = &http.Client{Timeout: 60 * time.Second}

func getWith(u, accept string, v any) error {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "flowsearch-pkgfetch (open source search engine)")
	req.Header.Set("Accept", accept)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func get(u string, v any) error { return getWith(u, "application/json", v) }

func day(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func npmSearch(kw string, pages int) []line {
	var out []line
	for p := 0; p < pages; p++ {
		var r struct {
			Objects []struct {
				Package struct {
					Name, Version, Description, Date string
					Links                            struct{ Npm string }
				}
			}
		}
		if err := get("https://registry.npmjs.org/-/v1/search?size=250&from="+fmt.Sprint(p*250)+"&text="+url.QueryEscape(kw), &r); err != nil {
			fmt.Fprintln(os.Stderr, "npm", kw, err)
			break
		}
		for _, o := range r.Objects {
			k := o.Package
			u := k.Links.Npm
			if u == "" {
				u = "https://www.npmjs.com/package/" + k.Name
			}
			out = append(out, line{U: u, T: k.Name, D: k.Description, V: k.Version, Reg: "npm", Date: day(k.Date)})
		}
		if len(r.Objects) < 250 {
			break
		}
		time.Sleep(time.Second)
	}
	return out
}

func cratesSearch(kw string, pages int) []line {
	var out []line
	for p := 1; p <= pages; p++ {
		var r struct {
			Crates []struct {
				Name, Max_version, Description, Updated_at string
				Downloads                                  int64
			}
		}
		if err := get("https://crates.io/api/v1/crates?per_page=100&sort=downloads&page="+fmt.Sprint(p)+"&q="+url.QueryEscape(kw), &r); err != nil {
			fmt.Fprintln(os.Stderr, "crates", kw, err)
			break
		}
		for _, c := range r.Crates {
			out = append(out, line{U: "https://crates.io/crates/" + c.Name, T: c.Name, D: c.Description, V: c.Max_version, Reg: "crates", Dl: c.Downloads, Date: day(c.Updated_at)})
		}
		if len(r.Crates) < 100 {
			break
		}
		time.Sleep(time.Second) // crates.io asks for at most one request per second
	}
	return out
}

// PyPI: all names (read once) and the download counts of the most downloaded ones (read once)
var (
	pyOnce  sync.Once
	pyNames []string
	pyDl    map[string]int64
)

func pyLoad() {
	var idx struct {
		Projects []struct{ Name string }
	}
	if err := getWith("https://pypi.org/simple/", "application/vnd.pypi.simple.v1+json", &idx); err != nil {
		fmt.Fprintln(os.Stderr, "pypi names", err)
	}
	for _, p := range idx.Projects {
		pyNames = append(pyNames, p.Name)
	}
	pyDl = map[string]int64{}
	var top struct {
		Rows []struct {
			Project  string `json:"project"`
			Download int64  `json:"download_count"`
		} `json:"rows"`
	}
	if err := get("https://hugovk.github.io/top-pypi-packages/top-pypi-packages.min.json", &top); err != nil {
		fmt.Fprintln(os.Stderr, "pypi top list", err)
	}
	for _, r := range top.Rows {
		pyDl[strings.ToLower(r.Project)] = r.Download
	}
	fmt.Printf("pypi: %d package names, %d with download counts\n", len(pyNames), len(pyDl))
}

func pypiSearch(kw string, pages int) []line {
	pyOnce.Do(pyLoad)
	k := strings.ToLower(strings.ReplaceAll(kw, "_", "-"))
	var names []string
	for _, n := range pyNames {
		if strings.Contains(n, k) {
			names = append(names, n)
		}
	}
	sort.SliceStable(names, func(i, j int) bool { return pyDl[names[i]] > pyDl[names[j]] })
	if max := pages * 100; len(names) > max {
		names = names[:max]
	}
	out := make([]line, len(names))
	ok := make([]bool, len(names))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, name := range names {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, name string) {
			defer wg.Done()
			defer func() { <-sem }()
			var p struct {
				Info struct{ Name, Version, Summary string }
				Urls []struct{ Upload_time string }
			}
			if err := get("https://pypi.org/pypi/"+url.PathEscape(name)+"/json", &p); err != nil {
				return
			}
			d := ""
			if len(p.Urls) > 0 {
				d = day(p.Urls[0].Upload_time)
			}
			out[i] = line{U: "https://pypi.org/project/" + p.Info.Name + "/", T: p.Info.Name, D: p.Info.Summary, V: p.Info.Version, Reg: "pypi", Dl: pyDl[name], Date: d}
			ok[i] = true
		}(i, name)
	}
	wg.Wait()
	var res []line
	for i := range out {
		if ok[i] {
			res = append(res, out[i])
		}
	}
	return res
}

func main() {
	file := flag.String("file", "/media/data/mysearch/packages.jsonl", "the packages file")
	pages := flag.Int("pages", 2, "pages of results per keyword and registry (100 to 250 packages each)")
	words := flag.String("words", "", "file with one keyword per line")
	flag.Parse()
	kws := flag.Args()
	if *words != "" {
		if f, err := os.Open(*words); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				if w := strings.TrimSpace(sc.Text()); w != "" {
					kws = append(kws, w)
				}
			}
			f.Close()
		}
	}
	if len(kws) == 0 {
		fmt.Fprintln(os.Stderr, "usage: pkgfetch [-file F] [-pages N] keyword ... | -words file")
		os.Exit(2)
	}
	// what the file already holds: address -> version
	have := map[string]string{}
	if f, err := os.Open(*file); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var l line
			if json.Unmarshal(sc.Bytes(), &l) == nil && l.U != "" {
				have[l.U] = l.V
			}
		}
		f.Close()
	}
	out, err := os.OpenFile(*file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	added, updated := 0, 0
	for _, kw := range kws {
		got := append(append(npmSearch(kw, *pages), cratesSearch(kw, *pages)...), pypiSearch(kw, *pages)...)
		n := 0
		for _, l := range got {
			old, ok := have[l.U]
			if ok && old == l.V {
				continue
			}
			if ok {
				updated++
			} else {
				added++
			}
			have[l.U] = l.V
			enc.Encode(l)
			n++
		}
		fmt.Printf("%-24s %4d found, %4d new or changed\n", kw, len(got), n)
	}
	fmt.Printf("done: %d added, %d updated\n", added, updated)
}
