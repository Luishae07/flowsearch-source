// cloudfetch makes ONE picture of the clouds over the whole Earth for earth.flowsearch.org, with ONE request.
// The request fetches a ready-made global cloud map (a grey picture of the whole Earth, white = cloud, drawn from weather satellites; the
// community "xplanet" cloud map). This tool turns it into the picture the earth page uses: Web Mercator (so map tiles can be cut out of it),
// soft white clouds, transparent everywhere else.
//
//	go run ./cmd/cloudfetch -out /srv/uploads/flowsites/earth/data/clouds.png
//	go run ./cmd/cloudfetch -url https://example.org/other-cloud-map.jpg      (any plain equirectangular grey cloud map)
//
// It is run by hand when a new picture is wanted; the earth page never fetches clouds from anyone else, it only loads this one file from our server.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"time"
)

func main() {
	out := flag.String("out", "clouds.png", "the picture to write")
	src := flag.String("url", "https://clouds.matteason.co.uk/images/4096x2048/clouds.jpg", "the global cloud map to fetch (one request)")
	size := flag.Int("size", 2048, "width and height of the picture in pixels")
	flag.Parse()

	req, _ := http.NewRequest("GET", *src, nil)
	req.Header.Set("User-Agent", "flowsearch-clouds (open source search engine)")
	resp, err := (&http.Client{Timeout: 120 * time.Second}).Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fetch:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		fmt.Fprintln(os.Stderr, "fetch: HTTP", resp.StatusCode)
		os.Exit(1)
	}
	in, _, err := image.Decode(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		fmt.Fprintln(os.Stderr, "the answer is not a picture:", err)
		os.Exit(1)
	}
	b := in.Bounds()
	W, H := b.Dx(), b.Dy()
	lum := func(x, y int) float64 { // brightness 0..1, longitude wrapping round
		x = ((x % W) + W) % W
		if y < 0 {
			y = 0
		}
		if y >= H {
			y = H - 1
		}
		r, g, bl, _ := in.At(b.Min.X+x, b.Min.Y+y).RGBA()
		return (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bl)) / 65535
	}

	n := *size
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		merc := math.Pi * (1 - 2*(float64(y)+0.5)/float64(n)) // Web Mercator row -> latitude
		lat := math.Atan(math.Sinh(merc)) * 180 / math.Pi
		fy := (90-lat)/180*float64(H) - 0.5
		j := int(math.Floor(fy))
		ty := fy - float64(j)
		for x := 0; x < n; x++ {
			lon := (float64(x)+0.5)/float64(n)*360 - 180
			fx := (lon+180)/360*float64(W) - 0.5
			i := int(math.Floor(fx))
			tx := fx - float64(i)
			v := (lum(i, j)*(1-tx)+lum(i+1, j)*tx)*(1-ty) + (lum(i, j+1)*(1-tx)+lum(i+1, j+1)*tx)*ty
			a := math.Pow(smooth(0.72, 1.0, v), 1.8) * 0.6 // only the very densest cloud is kept, thin and wispy; haze is dropped
			img.SetNRGBA(x, y, color.NRGBA{244, 247, 252, uint8(255 * a)})
		}
	}
	tmp := *out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f.Close()
	if err := os.Rename(tmp, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out, n, "x", n, "from one picture of", W, "x", H)
}

func smooth(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}
