package main

// A weather card above the results for searches like "what's the weather in Yakutsk?", "weather berlin" or "wetter in
// the place name. The place is looked up at Nominatim (OpenStreetMap; at most one question a second, answers kept for a day),
// the numbers come from our own weather service on this machine (weather.flowsearch.org). Nothing about the visitor is
// sent anywhere: both are asked by this server, with the place name or its position only.

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var weatherAsks = []*regexp.Regexp{
	regexp.MustCompile(`^(?:(?:what(?:'s|’s| is|s)?|how(?:'s|’s| is|s)?|wie (?:ist|wird)) )?(?:the |das )?(?:weather|wetter|forecast|wettervorhersage)(?: like| today| tomorrow| now| right now| heute| morgen| jetzt)* (?:in|for|at|von|für|bei) (.+)$`),
	regexp.MustCompile(`^(?:weather|wetter) (.+)$`),
	regexp.MustCompile(`^(.+?) (?:weather|wetter)$`),
}

// weatherPlaceIn: the place a weather question asks about, "" if the search is not one.
func weatherPlaceIn(q string) string {
	low := strings.Join(strings.Fields(strings.ToLower(strings.TrimRight(strings.TrimSpace(q), "?!. "))), " ")
	if len(low) > 90 {
		return ""
	}
	for _, re := range weatherAsks {
		if m := re.FindStringSubmatch(low); m != nil {
			place := m[1]
			for _, tail := range []string{" right now", " today", " tomorrow", " now", " like", " heute", " morgen", " jetzt"} {
				place = strings.TrimSuffix(place, tail)
			}
			if len([]rune(place)) < 2 || len(strings.Fields(place)) > 5 {
				return ""
			}
			return place
		}
	}
	return ""
}

type weatherSpot struct {
	name     string
	lat, lon float64
	ok       bool
	at       time.Time
}

var (
	wcMu     sync.Mutex
	wcSpots  = map[string]weatherSpot{}
	wcAsked  time.Time
	wcClient = &http.Client{Timeout: 4 * time.Second}
)

func weatherFind(place, lang string) (weatherSpot, bool) {
	key := lang + "|" + place
	wcMu.Lock()
	if s, known := wcSpots[key]; known && time.Since(s.at) < 24*time.Hour {
		wcMu.Unlock()
		return s, s.ok
	}
	if time.Since(wcAsked) < 1100*time.Millisecond { // Nominatim's rule; this search goes without a card
		wcMu.Unlock()
		return weatherSpot{}, false
	}
	wcAsked = time.Now()
	wcMu.Unlock()
	req, _ := http.NewRequest("GET", "https://nominatim.openstreetmap.org/search?format=jsonv2&limit=1&accept-language="+lang+"&q="+url.QueryEscape(place), nil)
	req.Header.Set("User-Agent", "Flowsearch/1.0 (+https://flowsearch.org)")
	resp, err := wcClient.Do(req)
	if err != nil {
		return weatherSpot{}, false
	}
	defer resp.Body.Close()
	var found []struct {
		Lat, Lon   string
		Category   string
		Name       string
		Display    string  `json:"display_name"`
		Importance float64 `json:"importance"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&found) != nil {
		return weatherSpot{}, false
	}
	s := weatherSpot{at: time.Now()}
	if len(found) > 0 && (found[0].Category == "place" || found[0].Category == "boundary") && found[0].Importance > 0.25 {
		f := found[0]
		s.lat, _ = strconv.ParseFloat(f.Lat, 64)
		s.lon, _ = strconv.ParseFloat(f.Lon, 64)
		parts := strings.Split(f.Display, ", ")
		s.name = f.Name
		if s.name == "" {
			s.name = parts[0]
		}
		if len(parts) > 1 && parts[len(parts)-1] != s.name {
			s.name += ", " + parts[len(parts)-1]
		}
		s.ok = true
	}
	wcMu.Lock()
	if len(wcSpots) > 5000 {
		wcSpots = map[string]weatherSpot{}
	}
	wcSpots[key] = s
	wcMu.Unlock()
	return s, s.ok
}

func weatherSign(cloud, precip, temp float64) (string, string, string) {
	switch {
	case precip >= 0.1 && temp < 1:
		return "🌨", "Snow", "Schnee"
	case precip >= 0.1:
		return "🌧", "Rain", "Regen"
	case cloud >= 80:
		return "☁️", "Cloudy", "Bedeckt"
	case cloud >= 35:
		return "⛅", "Partly cloudy", "Teils bewölkt"
	}
	return "☀️", "Clear", "Klar"
}

const weatherCSS = `<style>.wx{max-width:640px;margin:16px 0;padding:18px 20px;border-radius:20px;border:1px solid var(--line);background:var(--card)}.wx-top{display:flex;align-items:center;gap:14px;flex-wrap:wrap}.wx-ico{font-size:46px;line-height:1}.wx-t{font-size:44px;font-weight:700;letter-spacing:-.03em;line-height:1.05}.wx-w{color:var(--dim);font-size:14px}.wx h3{margin:0 0 10px;font-size:15px}.wx-days{display:grid;grid-template-columns:repeat(auto-fit,minmax(86px,1fr));gap:8px;margin-top:14px}.wx-days div{border:1px solid var(--line);border-radius:12px;padding:8px;text-align:center;font-size:13.5px}.wx-days b{display:block;font-size:22px}.wx-src{margin-top:10px;font-size:12px;color:var(--dim)}</style>`

// weatherCard: the card for a weather search, "" for every other search (or when the place or the numbers are not to be had).
func weatherCard(q string, de bool) string {
	place := weatherPlaceIn(q)
	if place == "" || adultQuery(place) {
		return ""
	}
	lang := "en"
	if de {
		lang = "de"
	}
	spot, ok := weatherFind(place, lang)
	if !ok {
		return ""
	}
	resp, err := wcClient.Get(fmt.Sprintf("http://127.0.0.1:8861/api/weather?lat=%.3f&lon=%.3f", spot.lat, spot.lon))
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var w struct {
		UTCOffset int `json:"utcOffset"`
		Hours     []struct {
			T                                      int64
			Temp, Precip, Wind, Cloud, Hum, Gust float64
		}
		Days []struct {
			Date                      string
			Tmin, Tmax, Precip, Cloud float64
		}
		Sources []struct {
			Name string
			OK   bool
		}
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&w) != nil || len(w.Hours) == 0 {
		return ""
	}
	now := time.Now().Unix()
	h := w.Hours[0]
	for _, x := range w.Hours {
		if math.Abs(float64(x.T-now)) < math.Abs(float64(h.T-now)) {
			h = x
		}
	}
	say := func(en, german string) string {
		if de {
			return german
		}
		return en
	}
	icon, en, german := weatherSign(h.Cloud, h.Precip, h.Temp)
	local := time.Now().UTC().Add(time.Duration(w.UTCOffset) * time.Second)
	var b strings.Builder
	fmt.Fprintf(&b, `%s<div class=wx><h3>%s %s · %s %s</h3><div class=wx-top><span class=wx-ico aria-hidden=true>%s</span><span class=wx-t>%.0f °C</span><div><div>%s</div><div class=wx-w>%s %.0f m/s · %s %.0f%% · %.0f °F</div></div></div><div class=wx-days>`,
		weatherCSS, say("Weather in", "Wetter in"), html.EscapeString(spot.name), say("local time", "Ortszeit"), local.Format("15:04"), icon, h.Temp, say(en, german), say("Wind", "Wind"), h.Wind, say("Humidity", "Feuchte"), h.Hum, h.Temp*1.8+32)
	today, shown := local.Format("2006-01-02"), 0
	germanDays := [...]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}
	for _, d := range w.Days {
		if d.Date < today || shown >= 5 {
			continue
		}
		name := d.Date
		if t, err := time.Parse("2006-01-02", d.Date); err == nil {
			name = t.Format("Mon")
			if de {
				name = germanDays[t.Weekday()]
			}
		}
		if d.Date == today {
			name = say("Today", "Heute")
		}
		sign, _, _ := weatherSign(d.Cloud, d.Precip/12, d.Tmax) // a day's sum: a little rain over a whole day is not a rainy day
		fmt.Fprintf(&b, `<div>%s<b aria-hidden=true>%s</b>%.0f° / %.0f°</div>`, html.EscapeString(name), sign, d.Tmax, d.Tmin)
		shown++
	}
	var names []string
	for _, s := range w.Sources {
		if s.OK {
			names = append(names, s.Name)
		}
	}
	fmt.Fprintf(&b, `</div><div class=wx-src><a href="https://weather.flowsearch.org">Flowsearch Weather</a> · %s: %s · %s © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a></div></div>`,
		say("forecasts", "Vorhersagen"), html.EscapeString(strings.Join(names, ", ")), say("place", "Ort"))
	return b.String()
}
