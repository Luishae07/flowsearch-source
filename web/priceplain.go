package main

// The second way to read a product page for "Update price": a plain request to the page, and the title, price, rating, number of reviews, brand and picture
// are taken from its HTML. It is used when the Browser Use browser (priceupdate.go) cannot read a page: Amazon sometimes shows that browser an error page
// ("Page Not Found", /error/500) for a product that is really there, while a plain request gets the product page.

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	plTitle   = regexp.MustCompile(`(?s)<span[^>]*id="productTitle"[^>]*>\s*(.*?)\s*</span>`)
	plPrice   = regexp.MustCompile(`(?s)class="a-price[^"]*"[^>]*>\s*<span class="a-offscreen">\s*([^<]+?)\s*</span>`)
	plRating  = regexp.MustCompile(`class="a-icon-alt">\s*([0-9][0-9.,]* (?:out of 5 stars|von 5 Sternen))`)
	plReviews = regexp.MustCompile(`(?s)id="acrCustomerReviewText"[^>]*>\s*\(?\s*([0-9][0-9.,]*)`)
	plBrand   = regexp.MustCompile(`(?s)id="bylineInfo"[^>]*>\s*([^<]+?)\s*<`)
	plImg     = regexp.MustCompile(`id="landingImage"[^>]*?src="([^"]+)"`)
)

// currencyOK: an amazon.com price must be in dollars, an amazon.de price in euros; a price in the wrong currency is never saved. An empty price is fine.
func currencyOK(u, price string) bool {
	if strings.TrimSpace(price) == "" {
		return true
	}
	if strings.Contains(u, "amazon.de") {
		return strings.Contains(price, "€") || strings.Contains(price, "EUR")
	}
	return strings.Contains(price, "$")
}

func readPlain(u string) (priceResult, error) {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36")
	lang := "en-US,en;q=0.9"
	if strings.Contains(u, "amazon.de") {
		lang = "de-DE,de;q=0.9"
	}
	req.Header.Set("Accept-Language", lang)
	if strings.Contains(u, "amazon.de") {
		req.Header.Set("Cookie", "i18n-prefs=EUR; lc-acbde=de_DE")
	} else {
		req.Header.Set("Cookie", "i18n-prefs=USD; lc-main=en_US") // the server is in Germany: without this Amazon shows euros on amazon.com
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return priceResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return priceResult{}, fmt.Errorf("plain request: HTTP %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	s := string(b)
	if strings.Contains(s, "Enter the characters you see below") || strings.Contains(s, "api-services-support@amazon.com") {
		return priceResult{}, fmt.Errorf("plain request: Amazon asks for a check")
	}
	get := func(re *regexp.Regexp) string {
		if m := re.FindStringSubmatch(s); m != nil {
			return strings.Join(strings.Fields(html.UnescapeString(m[1])), " ")
		}
		return ""
	}
	res := priceResult{Title: get(plTitle), Price: get(plPrice), Rating: get(plRating), Brand: get(plBrand), Img: get(plImg)}
	if n := get(plReviews); n != "" {
		res.Reviews = "(" + n + ")"
	}
	if res.Title == "" {
		return priceResult{}, fmt.Errorf("plain request: the page has no product on it")
	}
	return res, nil
}
