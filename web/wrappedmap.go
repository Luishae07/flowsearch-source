package main

// The map of /wrapped: Natural Earth countries (public domain, <data>/naturalearth) drawn as one small SVG, flat
// (equirectangular), with the countries of the top websites filled in and their place numbers on them.

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"strings"
	"sync"
)

type mapCountry struct {
	code, path string
	x, y       float64 // where Natural Earth puts the country's name
}

var (
	mapOnce      sync.Once
	mapCountries []mapCountry
)

func mapLoad() {
	raw, err := os.ReadFile(fsData + "/naturalearth/ne_50m_admin_0_countries.geojson")
	if err != nil {
		return
	}
	var geo struct {
		Features []struct {
			Properties struct {
				Code string  `json:"ISO_A2_EH"`
				X    float64 `json:"LABEL_X"`
				Y    float64 `json:"LABEL_Y"`
			} `json:"properties"`
			Geometry struct {
				Type        string          `json:"type"`
				Coordinates json.RawMessage `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if json.Unmarshal(raw, &geo) != nil {
		return
	}
	for _, f := range geo.Features {
		var polys [][][][2]float64
		if f.Geometry.Type == "Polygon" {
			var p [][][2]float64
			json.Unmarshal(f.Geometry.Coordinates, &p)
			polys = [][][][2]float64{p}
		} else {
			json.Unmarshal(f.Geometry.Coordinates, &polys)
		}
		var d strings.Builder
		for _, p := range polys {
			if len(p) == 0 {
				continue
			}
			lx, ly, n := 1e9, 1e9, 0
			var ring strings.Builder
			for _, c := range p[0] {
				x, y := c[0]+180, 90-c[1]
				if math.Abs(x-lx)+math.Abs(y-ly) < .9 { // the map is small: points closer than this add nothing
					continue
				}
				lx, ly = x, y
				cmd := "L"
				if n == 0 {
					cmd = "M"
				}
				fmt.Fprintf(&ring, "%s%.1f %.1f", cmd, x, y)
				n++
			}
			if n > 2 {
				d.WriteString(ring.String() + "Z")
			}
		}
		mapCountries = append(mapCountries, mapCountry{f.Properties.Code, d.String(), f.Properties.X + 180, 90 - f.Properties.Y})
	}
}

// worldMap: the SVG with these country codes marked; places[i] is the country of the website with place i+1.
func worldMap(places []string) string {
	mapOnce.Do(mapLoad)
	if len(mapCountries) == 0 {
		return ""
	}
	marked := map[string][]string{}
	for i, code := range places {
		if code != "" {
			marked[code] = append(marked[code], fmt.Sprint(i+1))
		}
	}
	var b, pins strings.Builder
	b.WriteString(`<svg viewBox="0 6 360 142" role=img aria-label="World map of where the top websites' addresses are registered" style="width:100%;height:auto;display:block;overflow:visible">`)
	for _, c := range mapCountries {
		fill := `var(--ink)" fill-opacity=".28`
		if len(marked[c.code]) > 0 {
			fill = `var(--ink)`
			label := html.EscapeString(strings.Join(marked[c.code], " "))
			w := 6 + 3.8*float64(len(label))
			fmt.Fprintf(&pins, `<rect x="%.1f" y="%.1f" width="%.1f" height="12" rx="6" fill="#fff" stroke="#000" stroke-width=".7"/><text x="%.1f" y="%.1f" text-anchor="middle" font-size="8.5" font-weight="900" fill="#000">%s</text>`,
				c.x-w/2, c.y-6, w, c.x, c.y+3.1, label)
			delete(marked, c.code) // one pin, even if the country is listed twice in the data
		}
		fmt.Fprintf(&b, `<path d="%s" fill="%s" stroke="var(--bg)" stroke-width=".25"/>`, c.path, fill)
	}
	return b.String() + pins.String() + `</svg>`
}
