// camfetch reads the public camera lists of official government sources and writes them to webcams.jsonl (the file the Webcams tab reads).
// It writes a camera LIST only (name, place, position, the address of the live picture); no pictures are stored.
// Each run replaces the file with the current list, so cameras that went offline drop out.
//
//	USGS Ashcam (volcano cameras, public domain)   avo-volcview.wr.usgs.gov/ashcam-api
//	Digitraffic road weather cameras, Finland      tie.digitraffic.fi (Fintraffic, CC BY 4.0)
//	Caltrans road cameras, California              cwwp2.dot.ca.gov (district lists)
//
//	camfetch [-file webcams.jsonl]
package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type cam struct {
	ID     string  `json:"id"`
	T      string  `json:"t"`
	Place  string  `json:"place"`
	Cc     string  `json:"cc"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Img    string  `json:"img"`
	Page   string  `json:"page"`
	Src    string  `json:"src"`
	Credit string  `json:"credit"`
	Kind   string  `json:"kind"`
	Video  string  `json:"video,omitempty"`
}

var client = &http.Client{Timeout: 60 * time.Second}

func get(u string, v any) error {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "flowsearch-camfetch (open source search engine)")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func id(img string) string {
	h := sha1.Sum([]byte(img))
	return hex.EncodeToString(h[:])[:12]
}

func f(s string) float64 {
	var x float64
	fmt.Sscan(strings.TrimSpace(s), &x)
	return x
}

func usgs() []cam {
	var raw struct {
		Webcams []map[string]any `json:"webcams"`
	}
	if err := get("https://avo-volcview.wr.usgs.gov/ashcam-api/webcamApi/webcams", &raw); err != nil {
		fmt.Fprintln(os.Stderr, "usgs", err)
		return nil
	}
	var out []cam
	cutoff := time.Now().Add(-60 * 24 * time.Hour).Unix()
	for _, w := range raw.Webcams {
		s := func(k string) string { v, _ := w[k].(string); return v }
		n := func(k string) float64 { v, _ := w[k].(float64); return v }
		if s("hasImages") != "Y" || int64(n("lastImageTimestamp")) < cutoff || s("currentMediumImageUrl") == "" {
			continue
		}
		page := s("externalUrl")
		if page == "" {
			page = "https://volcview.wr.usgs.gov/"
		}
		place := "Volcano cameras"
		if v := s("vName"); v != "" {
			place = v + " volcano"
		}
		out = append(out, cam{ID: id(s("currentMediumImageUrl")), T: s("webcamName"), Place: place, Cc: "US", Lat: n("latitude"), Lon: n("longitude"),
			Img: s("currentMediumImageUrl"), Page: page, Src: "USGS Volcano Hazards Program", Credit: "USGS (public domain)", Kind: "volcano"})
	}
	return out
}

func digitraffic() []cam {
	var r struct {
		Features []struct {
			Geometry struct {
				Coordinates []float64
			}
			Properties struct {
				ID, Name, CollectionStatus string
				Presets                    []struct {
					ID           string
					InCollection bool
				}
			}
		}
	}
	if err := get("https://tie.digitraffic.fi/api/weathercam/v1/stations", &r); err != nil {
		fmt.Fprintln(os.Stderr, "digitraffic", err)
		return nil
	}
	var out []cam
	for _, s := range r.Features {
		p := s.Properties
		if p.CollectionStatus != "GATHERING" || len(s.Geometry.Coordinates) < 2 {
			continue
		}
		title := strings.ReplaceAll(p.Name, "_", " ")
		if i := strings.Index(p.Name, "_"); i > 0 {
			title = strings.ReplaceAll(p.Name[i+1:], "_", " ") + " (road " + p.Name[:i] + ")"
		}
		for _, pr := range p.Presets {
			if !pr.InCollection {
				continue
			}
			img := "https://weathercam.digitraffic.fi/" + pr.ID + ".jpg"
			out = append(out, cam{ID: id(img), T: title, Place: "Finland", Cc: "FI", Lon: s.Geometry.Coordinates[0], Lat: s.Geometry.Coordinates[1],
				Img: img, Page: "https://www.digitraffic.fi/en/road-traffic/", Src: "Digitraffic / Fintraffic", Credit: "Fintraffic / digitraffic.fi (CC BY 4.0)", Kind: "road"})
		}
	}
	return out
}

func caltrans() []cam {
	var out []cam
	for d := 1; d <= 12; d++ {
		var r struct {
			Data []struct {
				Cctv struct {
					Location struct {
						LocationName, NearbyPlace, Longitude, Latitude, County, Route string
					}
					InService string
					ImageData struct {
						StreamingVideoURL string
						Static            struct {
							CurrentImageURL string
						}
					}
				}
			}
		}
		u := fmt.Sprintf("https://cwwp2.dot.ca.gov/data/d%d/cctv/cctvStatusD%02d.json", d, d)
		if err := get(u, &r); err != nil {
			fmt.Fprintln(os.Stderr, "caltrans", d, err)
			continue
		}
		for _, c := range r.Data {
			l := c.Cctv.Location
			img := c.Cctv.ImageData.Static.CurrentImageURL
			if c.Cctv.InService != "true" || !strings.HasPrefix(img, "https://") || l.LocationName == "" {
				continue
			}
			place := l.NearbyPlace
			if l.County != "" {
				if place != "" {
					place += ", "
				}
				place += l.County + " County, California"
			}
			video := c.Cctv.ImageData.StreamingVideoURL
			if !strings.HasPrefix(video, "https://") || !strings.HasSuffix(video, ".m3u8") {
				video = ""
			}
			out = append(out, cam{ID: id(img), T: l.LocationName, Place: place, Cc: "US", Lat: f(l.Latitude), Lon: f(l.Longitude),
				Img: img, Page: "https://quickmap.dot.ca.gov/", Src: "Caltrans", Credit: "Caltrans (California Department of Transportation)", Kind: "road", Video: video})
		}
		time.Sleep(500 * time.Millisecond)
	}
	return out
}

// tfl: the JamCam road cameras of Transport for London (open data, no key)
func tfl() []cam {
	var r []struct {
		CommonName string
		Lat, Lon   float64
		Props      []struct{ Key, Value string } `json:"additionalProperties"`
	}
	if err := get("https://api.tfl.gov.uk/Place/Type/JamCam", &r); err != nil {
		fmt.Fprintln(os.Stderr, "tfl", err)
		return nil
	}
	var out []cam
	for _, c := range r {
		img, avail, video := "", false, ""
		for _, p := range c.Props {
			if p.Key == "imageUrl" {
				img = p.Value
			}
			if p.Key == "videoUrl" && strings.HasPrefix(p.Value, "https://") && strings.HasSuffix(p.Value, ".mp4") {
				video = p.Value
			}
			if p.Key == "available" {
				avail = p.Value == "true"
			}
		}
		if !avail || !strings.HasPrefix(img, "https://") || c.CommonName == "" {
			continue
		}
		out = append(out, cam{ID: id(img), T: strings.TrimSpace(c.CommonName), Place: "London, United Kingdom", Cc: "GB", Lat: c.Lat, Lon: c.Lon,
			Img: img, Page: "https://tfl.gov.uk/traffic/status/", Src: "Transport for London", Credit: "Powered by TfL Open Data", Kind: "road", Video: video})
	}
	return out
}

// drivebc: the highway cameras of British Columbia (no key); cameras marked stale are left out
func drivebc() []cam {
	var r []struct {
		ID          int
		Name        string
		RegionName  string `json:"region_name"`
		MarkedStale bool   `json:"marked_stale"`
		Location    struct{ Coordinates []float64 }
	}
	if err := get("https://www.drivebc.ca/api/webcams/", &r); err != nil {
		fmt.Fprintln(os.Stderr, "drivebc", err)
		return nil
	}
	var out []cam
	for _, c := range r {
		if c.MarkedStale || len(c.Location.Coordinates) < 2 || c.Name == "" {
			continue
		}
		img := fmt.Sprintf("https://www.drivebc.ca/images/%d.jpg", c.ID)
		place := "British Columbia, Canada"
		if c.RegionName != "" {
			place = c.RegionName + ", British Columbia, Canada"
		}
		out = append(out, cam{ID: id(img), T: c.Name, Place: place, Cc: "CA", Lon: c.Location.Coordinates[0], Lat: c.Location.Coordinates[1],
			Img: img, Page: "https://www.drivebc.ca/", Src: "DriveBC", Credit: "DriveBC / Province of British Columbia", Kind: "road"})
	}
	return out
}

// austin: the traffic cameras of the City of Austin (open data portal, no key); only cameras that are turned on
func austin() []cam {
	var r []struct {
		LocationName      string `json:"location_name"`
		Status            string `json:"camera_status"`
		ScreenshotAddress string `json:"screenshot_address"`
		Location          struct{ Coordinates []float64 }
	}
	if err := get("https://data.austintexas.gov/resource/b4k4-adkb.json?$limit=5000", &r); err != nil {
		fmt.Fprintln(os.Stderr, "austin", err)
		return nil
	}
	var out []cam
	for _, c := range r {
		if c.Status != "TURNED_ON" || !strings.HasPrefix(c.ScreenshotAddress, "https://") || len(c.Location.Coordinates) < 2 || c.LocationName == "" {
			continue
		}
		out = append(out, cam{ID: id(c.ScreenshotAddress), T: strings.TrimSpace(c.LocationName), Place: "Austin, Texas", Cc: "US", Lon: c.Location.Coordinates[0], Lat: c.Location.Coordinates[1],
			Img: c.ScreenshotAddress, Page: "https://data.austintexas.gov/Transportation-and-Mobility/Traffic-Cameras/b4k4-adkb", Src: "City of Austin", Credit: "City of Austin Transportation (open data)", Kind: "road"})
	}
	return out
}

var (
	miLatLon = regexp.MustCompile(`lat=(-?[0-9.]+)&(?:amp;)?lon=(-?[0-9.]+)`)
	miImg    = regexp.MustCompile(`src="(https://[^"]+)"`)
)

// midrive: the highway cameras of the Michigan Department of Transportation (MiDrive list, no key)
func midrive() []cam {
	var r []struct{ Route, County, Location, Image string }
	if err := get("https://mdotjboss.state.mi.us/MiDrive/camera/list", &r); err != nil {
		fmt.Fprintln(os.Stderr, "midrive", err)
		return nil
	}
	var out []cam
	for _, c := range r {
		ll := miLatLon.FindStringSubmatch(c.County)
		im := miImg.FindStringSubmatch(c.Image)
		if ll == nil || im == nil {
			continue
		}
		county := c.County
		if i := strings.Index(county, " <"); i > 0 {
			county = county[:i]
		}
		title := strings.TrimSpace(strings.TrimSpace(c.Route) + " " + strings.TrimSpace(c.Location))
		if title == "" {
			continue
		}
		out = append(out, cam{ID: id(im[1]), T: title, Place: strings.TrimSpace(county) + ", Michigan", Cc: "US", Lat: f(ll[1]), Lon: f(ll[2]),
			Img: im[1], Page: "https://mdotjboss.state.mi.us/MiDrive/map", Src: "MDOT MiDrive", Credit: "Michigan Department of Transportation (MiDrive)", Kind: "road"})
	}
	return out
}

// schneefernerhaus: the five webcams of the Environmental Research Station Schneefernerhaus on the Zugspitze, Germany
// (run by the Bavarian environment ministry; each picture has a fixed address that always shows the newest one)
func schneefernerhaus() []cam {
	views := []string{"Blick nach Südwesten (Schneefernerkopf)", "Blick nach Westen (Turmterrasse)", "Blick nach Südosten (Messterrasse)", "Blick nach Norden (Schneefernerhaus)", "Blick nach Nordosten (Zugspitze)"}
	var out []cam
	for i, v := range views {
		img := fmt.Sprintf("https://schneefernerhaus.de/fileadmin/data-delivery/camera%d.jpg", i+1)
		out = append(out, cam{ID: id(img), T: "Schneefernerhaus: " + v, Place: "Zugspitze, Bayern, Deutschland (2650 m)", Cc: "DE", Lat: 47.4167, Lon: 10.9796,
			Img: img, Page: "https://schneefernerhaus.de/en/daten/live-webcams/", Src: "Umweltforschungsstation Schneefernerhaus", Credit: "Umweltforschungsstation Schneefernerhaus (UFS), Zugspitze", Kind: "mountain"})
	}
	return out
}

// nsw: Live Traffic NSW cameras (Transport for NSW open data, CC BY 4.0, no key)
func nsw() []cam {
	var r struct {
		Features []struct {
			Geometry   struct{ Coordinates []float64 }
			Properties struct{ Title, View, Href string }
		}
	}
	if err := get("https://data.livetraffic.com/cameras/traffic-cam.json", &r); err != nil {
		fmt.Fprintln(os.Stderr, "nsw", err)
		return nil
	}
	var out []cam
	for _, c := range r.Features {
		p := c.Properties
		if !strings.HasPrefix(p.Href, "https://") || len(c.Geometry.Coordinates) < 2 || p.Title == "" {
			continue
		}
		place := "New South Wales, Australia"
		if p.View != "" {
			place = strings.TrimSpace(p.View) + " (New South Wales, Australia)"
		}
		out = append(out, cam{ID: id(p.Href), T: p.Title, Place: place, Cc: "AU", Lon: c.Geometry.Coordinates[0], Lat: c.Geometry.Coordinates[1],
			Img: p.Href, Page: "https://www.livetraffic.com/", Src: "Live Traffic NSW", Credit: "Transport for NSW (CC BY 4.0)", Kind: "road"})
	}
	return out
}

// iceland: the road cameras of the Icelandic Road and Coastal Administration (Vegagerðin, CC BY 4.0, no key); one line per view
func iceland() []cam {
	var r []struct {
		Myndavel, Vegheiti, Skyring, Slod string
		Breidd, Lengd                     float64
	}
	if err := get("https://gagnaveita.vegagerdin.is/api/vefmyndavelar2014_1", &r); err != nil {
		fmt.Fprintln(os.Stderr, "iceland", err)
		return nil
	}
	var out []cam
	for _, c := range r {
		if !strings.HasPrefix(c.Slod, "https://") || c.Myndavel == "" {
			continue
		}
		t := c.Myndavel
		if c.Skyring != "" {
			t += ": " + c.Skyring
		}
		out = append(out, cam{ID: id(c.Slod), T: t, Place: "Iceland", Cc: "IS", Lat: c.Breidd, Lon: c.Lengd,
			Img: c.Slod, Page: "https://umferdin.is/", Src: "Vegagerðin (Iceland)", Credit: "Vegagerðin, Icelandic Road and Coastal Administration (CC BY 4.0)", Kind: "road"})
	}
	return out
}

// calgary: City of Calgary traffic cameras (open data, Open Government Licence, no key)
func calgary() []cam {
	var r []struct {
		CameraURL      struct{ URL, Description string } `json:"camera_url"`
		CameraLocation string                            `json:"camera_location"`
		Point          struct{ Coordinates []float64 }
	}
	if err := get("https://data.calgary.ca/resource/k7p9-kppz.json?$limit=5000", &r); err != nil {
		fmt.Fprintln(os.Stderr, "calgary", err)
		return nil
	}
	var out []cam
	for _, c := range r {
		img := strings.Replace(c.CameraURL.URL, "http://", "https://", 1)
		if !strings.HasPrefix(img, "https://") || len(c.Point.Coordinates) < 2 || c.CameraLocation == "" {
			continue
		}
		out = append(out, cam{ID: id(img), T: c.CameraLocation, Place: "Calgary, Alberta, Canada", Cc: "CA", Lon: c.Point.Coordinates[0], Lat: c.Point.Coordinates[1],
			Img: img, Page: "https://www.calgary.ca/transportation/roads/traffic-cameras.html", Src: "City of Calgary", Credit: "City of Calgary (Open Government Licence)", Kind: "road"})
	}
	return out
}

// deldot: Delaware DOT cameras with live video (HLS), no key; there is no still picture, only the stream
func deldot() []cam {
	var r struct {
		VideoCameras []struct {
			Urls     struct{ M3u8s string }
			ID       string
			Title    string
			County   string
			Lat, Lon float64
			Enabled  bool
			Status   string
		}
	}
	if err := get("https://tmc.deldot.gov/json/videocamera.json", &r); err != nil {
		fmt.Fprintln(os.Stderr, "deldot", err)
		return nil
	}
	var out []cam
	for _, c := range r.VideoCameras {
		if !c.Enabled || c.Status != "Active" || !strings.HasPrefix(c.Urls.M3u8s, "https://") || !strings.HasSuffix(c.Urls.M3u8s, ".m3u8") || c.Title == "" {
			continue
		}
		place := "Delaware"
		if c.County != "" {
			place = c.County + " County, Delaware"
		}
		out = append(out, cam{ID: id(c.Urls.M3u8s), T: strings.TrimSpace(c.Title), Place: place, Cc: "US", Lat: c.Lat, Lon: c.Lon,
			Page: "https://deldot.gov/", Src: "DelDOT", Credit: "Delaware Department of Transportation (DelDOT)", Kind: "road", Video: c.Urls.M3u8s})
	}
	return out
}

// wsdot: Washington State DOT highway cameras (the layer of WSDOT's own travel map, no key); positions are in Web Mercator
func wsdot() []cam {
	var r struct {
		Features []struct {
			Attributes struct {
				CameraTitle, ImageURL, CompassDirection string
			}
			Geometry struct{ X, Y float64 }
		}
	}
	if err := get("https://data.wsdot.wa.gov/travelcenter/Cameras.json", &r); err != nil {
		fmt.Fprintln(os.Stderr, "wsdot", err)
		return nil
	}
	const rEarth = 6378137.0
	var out []cam
	for _, c := range r.Features {
		a := c.Attributes
		if !strings.HasPrefix(a.ImageURL, "https://") || a.CameraTitle == "" || c.Geometry.X == 0 {
			continue
		}
		lon := c.Geometry.X / rEarth * 180 / math.Pi
		lat := math.Atan(math.Sinh(c.Geometry.Y/rEarth)) * 180 / math.Pi
		t := strings.TrimSpace(a.CameraTitle)
		if a.CompassDirection != "" {
			t += " (" + a.CompassDirection + ")"
		}
		out = append(out, cam{ID: id(a.ImageURL), T: t, Place: "Washington State", Cc: "US", Lat: lat, Lon: lon,
			Img: a.ImageURL, Page: "https://wsdot.com/travel/real-time/map", Src: "WSDOT", Credit: "Washington State Department of Transportation", Kind: "road"})
	}
	return out
}

func main() {
	file := flag.String("file", "/media/data/mysearch/webcams.jsonl", "the webcams file")
	flag.Parse()
	var all []cam
	for _, src := range []struct {
		name string
		fn   func() []cam
	}{{"USGS volcano cameras", usgs}, {"Digitraffic Finland", digitraffic}, {"Caltrans California", caltrans}, {"TfL London", tfl}, {"DriveBC", drivebc}, {"Austin", austin}, {"Michigan MiDrive", midrive}, {"Schneefernerhaus (Germany)", schneefernerhaus}, {"Live Traffic NSW", nsw}, {"Iceland", iceland}, {"Calgary", calgary}, {"Delaware (video)", deldot}, {"WSDOT", wsdot}} {
		c := src.fn()
		fmt.Printf("%-24s %5d cameras\n", src.name, len(c))
		all = append(all, c...)
	}
	// the first webcam in the world: it watched a coffee pot in the Trojan Room of the Cambridge Computer Laboratory from 1991 and was switched off in 2001
	// (a pin on the earth with the story, no live picture)
	all = append(all, cam{ID: "history-trojan-room", T: "Trojan Room coffee pot: the first webcam in the world", Place: "Computer Laboratory, University of Cambridge, United Kingdom (1991 to 2001)",
		Cc: "GB", Lat: 52.2038, Lon: 0.1182, Page: "https://en.wikipedia.org/wiki/Trojan_Room_coffee_pot", Src: "Wikipedia", Credit: "Wikipedia (CC BY-SA 4.0)", Kind: "history"})
	// the oldest webcam that is still running: FogCam of San Francisco State University, on the air since 1994 (a live picture)
	all = append(all, cam{ID: "history-fogcam", T: "FogCam: the oldest webcam still running (since 1994)", Place: "San Francisco State University, California",
		Cc: "US", Lat: 37.7219, Lon: -122.4782, Img: "https://fogcam.org/fogcam2.jpg", Page: "https://fogcam.org/", Src: "FogCam", Credit: "FogCam, San Francisco State University", Kind: "history"})
	if len(all) == 0 {
		fmt.Fprintln(os.Stderr, "nothing read, the file is left as it was")
		os.Exit(1)
	}
	tmp := *file + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(out)
	seen := map[string]bool{}
	n := 0
	for _, c := range all {
		if seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		enc.Encode(c)
		n++
	}
	out.Close()
	if err := os.Rename(tmp, *file); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("done: %d cameras in %s\n", n, *file)
}
