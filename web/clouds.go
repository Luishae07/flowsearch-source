package main

// GET /api/clouds: clouds for the globe on the flight simulator's home page, as a grey picture of the whole world (white = cloud, black = clear).
// The clouds are drawn by this server from a real forecast: how much of the sky is covered comes from MET Norway (api.met.no locationforecast, CC BY 4.0),
// asked for a grid of 450 places; the shapes are made with smooth random noise (so a place with 20% cover gets small puffs and one with 90% is nearly solid).
// It is made again at most every three hours, only when somebody looks, and kept in /media/data/flight-globe/live.jpg. The visitor never talks to MET Norway.
// Until the first one is ready the still NASA cloud picture is sent.

import (
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"math"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	cloudLive  = "/media/data/flight-globe/live.jpg"
	cloudStill = "/media/data/flight-globe/clouds.jpg"
	cloudCols  = 30 // one forecast place every 12 degrees of longitude
	cloudRows  = 15 // and every 10 degrees of latitude, from 70 north to 70 south
	cloudW     = 2048
	cloudH     = 1024
)

var (
	cloudMu    sync.Mutex
	cloudTried time.Time
	cloudBusy  bool
)

func init() { http.HandleFunc("/api/clouds", apiClouds) }

// cloudCover: the share of the sky covered right now at one place (0 to 1)
func cloudCover(client *http.Client, lat, lon float64) (float64, error) {
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.met.no/weatherapi/locationforecast/2.0/compact?lat=%.2f&lon=%.2f", lat, lon), nil)
	req.Header.Set("User-Agent", "FlowsearchFlight/1.0 https://flowsearch.org/bots")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 203 {
		return 0, fmt.Errorf("MET Norway answered %d", resp.StatusCode)
	}
	var f struct {
		Properties struct {
			Timeseries []struct {
				Time time.Time `json:"time"`
				Data struct {
					Instant struct {
						Details struct {
							Cloud float64 `json:"cloud_area_fraction"`
						} `json:"details"`
					} `json:"instant"`
				} `json:"data"`
			} `json:"timeseries"`
		} `json:"properties"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&f); err != nil {
		return 0, err
	}
	best := -1.0
	for _, t := range f.Properties.Timeseries { // the last entry that is not in the future
		if best < 0 || !t.Time.After(time.Now()) {
			best = t.Data.Instant.Details.Cloud / 100
		}
		if t.Time.After(time.Now()) {
			break
		}
	}
	if best < 0 {
		return 0, fmt.Errorf("no forecast")
	}
	return best, nil
}

// smooth random noise in space (taken on the surface of a ball, so the picture has no seam and does not pinch at the poles)
func cloudHash(x, y, z int) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2147483647
	n = (n ^ (n >> 13)) * 1274126177
	return float64(n^(n>>16)) / float64(math.MaxUint32)
}

func cloudNoise(x, y, z float64) float64 {
	fx, fy, fz := math.Floor(x), math.Floor(y), math.Floor(z)
	ix, iy, iz := int(fx), int(fy), int(fz)
	tx, ty, tz := x-fx, y-fy, z-fz
	tx, ty, tz = tx*tx*(3-2*tx), ty*ty*(3-2*ty), tz*tz*(3-2*tz)
	mix := func(a, b, t float64) float64 { return a + (b-a)*t }
	return mix(
		mix(mix(cloudHash(ix, iy, iz), cloudHash(ix+1, iy, iz), tx), mix(cloudHash(ix, iy+1, iz), cloudHash(ix+1, iy+1, iz), tx), ty),
		mix(mix(cloudHash(ix, iy, iz+1), cloudHash(ix+1, iy, iz+1), tx), mix(cloudHash(ix, iy+1, iz+1), cloudHash(ix+1, iy+1, iz+1), tx), ty), tz)
}

func cloudFractal(x, y, z float64, octaves int) float64 {
	sum, amp, total := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * cloudNoise(x, y, z)
		total += amp
		amp *= 0.55
		x, y, z = x*2.1+17, y*2.1+5, z*2.1+11
	}
	return sum / total
}

// cloudDraw turns the grid of cover into the picture
func cloudDraw(grid []float64, seed float64) *image.Gray {
	out := image.NewGray(image.Rect(0, 0, cloudW, cloudH))
	at := func(col, row int) float64 {
		col = (col + cloudCols) % cloudCols
		row = min(max(row, 0), cloudRows-1)
		return grid[row*cloudCols+col]
	}
	for py := 0; py < cloudH; py++ {
		lat := 90 - 180*(float64(py)+0.5)/cloudH
		gy := (70 - lat) / 10
		r0 := int(math.Floor(gy))
		ty := gy - float64(r0)
		phi := lat * math.Pi / 180
		for px := 0; px < cloudW; px++ {
			lon := -180 + 360*(float64(px)+0.5)/cloudW
			gx := (lon + 180) / 12
			c0 := int(math.Floor(gx))
			tx := gx - float64(c0)
			cover := (at(c0, r0)*(1-tx)+at(c0+1, r0)*tx)*(1-ty) + (at(c0, r0+1)*(1-tx)+at(c0+1, r0+1)*tx)*ty
			lam := lon * math.Pi / 180
			x, y, z := math.Cos(phi)*math.Cos(lam), math.Cos(phi)*math.Sin(lam), math.Sin(phi)
			// bend the space a little first: that gives swirls and streaks instead of round blobs
			wx := cloudFractal(x*3+seed, y*3, z*3, 3) - 0.5
			wy := cloudFractal(x*3, y*3+seed, z*3, 3) - 0.5
			n := cloudFractal(x*9+wx*3.5, y*9+wy*3.5, z*16+seed, 5)
			u := 1 / (1 + math.Exp(-(n-0.5)/0.055)) // the noise spread evenly between 0 and 1
			a := (u - (1 - cover)) / 0.35
			a = math.Max(0, math.Min(1, a)) * (0.55 + 0.45*cover)
			out.Pix[py*out.Stride+px] = uint8(a * 255)
		}
	}
	return out
}

func cloudMake() {
	defer func() { cloudMu.Lock(); cloudBusy = false; cloudMu.Unlock() }()
	client := &http.Client{Timeout: 20 * time.Second}
	grid := make([]float64, cloudCols*cloudRows)
	failed := 0
	for row := 0; row < cloudRows; row++ {
		for col := 0; col < cloudCols; col++ {
			v, err := cloudCover(client, 70-10*float64(row), -180+12*float64(col))
			if err != nil {
				failed++
				if failed > 20 {
					log.Println("clouds:", err)
					return
				}
				v = 0.5
			}
			grid[row*cloudCols+col] = v
			time.Sleep(200 * time.Millisecond) // five a second, well within MET Norway's rules
		}
	}
	img := cloudDraw(grid, float64(time.Now().Unix()/10800%97))
	tmp := cloudLive + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		log.Println("clouds:", err)
		return
	}
	err = jpeg.Encode(f, img, &jpeg.Options{Quality: 85})
	if f.Close() == nil && err == nil {
		os.Rename(tmp, cloudLive)
	}
}

func apiClouds(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); tileOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	} else if !ownPage(r) {
		http.Error(w, "only for the pages of this site", http.StatusForbidden)
		return
	}
	info, err := os.Stat(cloudLive)
	cloudMu.Lock()
	if (err != nil || time.Since(info.ModTime()) > 3*time.Hour) && !cloudBusy && time.Since(cloudTried) > 15*time.Minute {
		cloudTried, cloudBusy = time.Now(), true
		go cloudMake() // the visitor does not wait for it
	}
	cloudMu.Unlock()
	path := cloudLive
	if err != nil {
		path = cloudStill
	}
	data, err := os.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	kind := "image/jpeg"
	if j := jxlBytes(data); j != nil {
		data, kind = j, "image/jxl"
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "public, max-age=900")
	w.Write(data)
}
