package main

// Searching a big website's name ("google", "firefox") puts that website itself first, from a fixed list: no lookups, so
// it costs no time. And pages that are only another language's copy of a page (?hl=ar-SA, /intl/zh-CN/) are left out of
// searches typed in Latin letters.

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// name searched -> title and address. To add a website, add a line.
var brands = map[string][2]string{
	"google": {"Google", "https://www.google.com/"}, "youtube": {"YouTube", "https://www.youtube.com/"}, "gmail": {"Gmail", "https://mail.google.com/"},
	"google maps": {"Google Maps", "https://maps.google.com/"}, "google translate": {"Google Translate", "https://translate.google.com/"}, "gemini": {"Google Gemini", "https://gemini.google.com/"},
	"google drive": {"Google Drive", "https://drive.google.com/"}, "bing": {"Bing", "https://www.bing.com/"}, "duckduckgo": {"DuckDuckGo", "https://duckduckgo.com/"},
	"yahoo": {"Yahoo", "https://www.yahoo.com/"}, "yandex": {"Yandex", "https://yandex.com/"}, "brave": {"Brave", "https://brave.com/"}, "ecosia": {"Ecosia", "https://www.ecosia.org/"},
	"wikipedia": {"Wikipedia", "https://www.wikipedia.org/"}, "openstreetmap": {"OpenStreetMap", "https://www.openstreetmap.org/"}, "archive": {"Internet Archive", "https://archive.org/"},
	"facebook": {"Facebook", "https://www.facebook.com/"}, "instagram": {"Instagram", "https://www.instagram.com/"}, "whatsapp": {"WhatsApp", "https://www.whatsapp.com/"},
	"twitter": {"X (Twitter)", "https://x.com/"}, "tiktok": {"TikTok", "https://www.tiktok.com/"}, "snapchat": {"Snapchat", "https://www.snapchat.com/"},
	"reddit": {"Reddit", "https://www.reddit.com/"}, "discord": {"Discord", "https://discord.com/"}, "telegram": {"Telegram", "https://telegram.org/"},
	"signal": {"Signal", "https://signal.org/"}, "linkedin": {"LinkedIn", "https://www.linkedin.com/"}, "pinterest": {"Pinterest", "https://www.pinterest.com/"},
	"twitch": {"Twitch", "https://www.twitch.tv/"}, "mastodon": {"Mastodon", "https://joinmastodon.org/"}, "lemmy": {"Lemmy", "https://join-lemmy.org/"},
	"amazon": {"Amazon", "https://www.amazon.com/"}, "ebay": {"eBay", "https://www.ebay.com/"}, "etsy": {"Etsy", "https://www.etsy.com/"},
	"aliexpress": {"AliExpress", "https://www.aliexpress.com/"}, "temu": {"Temu", "https://www.temu.com/"}, "walmart": {"Walmart", "https://www.walmart.com/"},
	"ikea": {"IKEA", "https://www.ikea.com/"}, "nike": {"Nike", "https://www.nike.com/"}, "adidas": {"Adidas", "https://www.adidas.com/"},
	"netflix": {"Netflix", "https://www.netflix.com/"}, "spotify": {"Spotify", "https://open.spotify.com/"}, "disney plus": {"Disney+", "https://www.disneyplus.com/"},
	"apple": {"Apple", "https://www.apple.com/"}, "icloud": {"iCloud", "https://www.icloud.com/"}, "microsoft": {"Microsoft", "https://www.microsoft.com/"},
	"outlook": {"Outlook", "https://outlook.live.com/"}, "office": {"Microsoft 365", "https://www.office.com/"}, "windows": {"Windows", "https://www.microsoft.com/windows"},
	"xbox": {"Xbox", "https://www.xbox.com/"}, "playstation": {"PlayStation", "https://www.playstation.com/"}, "nintendo": {"Nintendo", "https://www.nintendo.com/"},
	"steam": {"Steam", "https://store.steampowered.com/"}, "epic games": {"Epic Games", "https://store.epicgames.com/"}, "roblox": {"Roblox", "https://www.roblox.com/"},
	"minecraft": {"Minecraft", "https://www.minecraft.net/"}, "github": {"GitHub", "https://github.com/"}, "gitlab": {"GitLab", "https://gitlab.com/"},
	"stackoverflow": {"Stack Overflow", "https://stackoverflow.com/"}, "stack overflow": {"Stack Overflow", "https://stackoverflow.com/"},
	"firefox": {"Firefox", "https://www.firefox.com/"}, "mozilla": {"Mozilla", "https://www.mozilla.org/"}, "chrome": {"Google Chrome", "https://www.google.com/chrome/"},
	"debian": {"Debian", "https://www.debian.org/"}, "ubuntu": {"Ubuntu", "https://ubuntu.com/"}, "arch linux": {"Arch Linux", "https://archlinux.org/"},
	"pop os": {"Pop!_OS", "https://system76.com/pop/"}, "python": {"Python", "https://www.python.org/"}, "golang": {"Go", "https://go.dev/"},
	"rust": {"Rust", "https://www.rust-lang.org/"}, "docker": {"Docker", "https://www.docker.com/"}, "cloudflare": {"Cloudflare", "https://www.cloudflare.com/"},
	"openai": {"OpenAI", "https://openai.com/"}, "chatgpt": {"ChatGPT", "https://chatgpt.com/"}, "claude": {"Claude", "https://claude.ai/"}, "anthropic": {"Anthropic", "https://www.anthropic.com/"},
	"proton": {"Proton", "https://proton.me/"}, "paypal": {"PayPal", "https://www.paypal.com/"}, "zoom": {"Zoom", "https://zoom.us/"},
	"booking": {"Booking.com", "https://www.booking.com/"}, "airbnb": {"Airbnb", "https://www.airbnb.com/"}, "bbc": {"BBC", "https://www.bbc.com/"},
	"cnn": {"CNN", "https://edition.cnn.com/"}, "spiegel": {"DER SPIEGEL", "https://www.spiegel.de/"}, "tagesschau": {"tagesschau", "https://www.tagesschau.de/"},
	"flowsearch": {"Flowsearch", "https://flowsearch.org/"},
}

// the German pages get the German address where there is one
var brandsDE = map[string]string{"google": "https://www.google.de/", "amazon": "https://www.amazon.de/", "ebay": "https://www.ebay.de/",
	"wikipedia": "https://de.wikipedia.org/", "ikea": "https://www.ikea.com/de/de/"}

var (
	intlPath = regexp.MustCompile(`^/intl/([a-z]{2,3})([_-][A-Za-z0-9]+)?(/|$)`)
	langPath = regexp.MustCompile(`^/(ja|zh|ar|ko|ru|es|fr|it|pt|nl|pl|tr|vi|th|id|hi|he|fa|uk|cs|sv|da|fi|el|hu|ro|bg)([_-][A-Za-z]{2,4})?/?$`) // a front page in another language: /ja/
)

// otherLanguage: the address asks for a language that is neither English nor German.
func otherLanguage(raw string) bool {
	u, err := url.Parse(strings.ReplaceAll(raw, "&amp;", "&"))
	if err != nil {
		return false
	}
	lang := u.Query().Get("hl")
	if m := intlPath.FindStringSubmatch(u.Path); lang == "" && m != nil {
		lang = m[1]
	}
	if m := langPath.FindStringSubmatch(u.Path); lang == "" && m != nil {
		lang = m[1]
	}
	lang = strings.ToLower(lang)
	return lang != "" && lang != "all" && !strings.HasPrefix(lang, "en") && !strings.HasPrefix(lang, "de")
}

// navigate puts the website itself first among the results and drops the other-language copies.
func navigate(q string, de bool, page int, results []result) []result {
	latin := true
	for _, c := range q {
		if unicode.IsLetter(c) && !unicode.Is(unicode.Latin, c) {
			latin = false
		}
	}
	kept := results[:0]
	for _, r := range results {
		if !latin || !otherLanguage(r.URL) {
			kept = append(kept, r)
		}
	}
	name := strings.Join(strings.Fields(strings.ToLower(q)), " ")
	name = strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(name, "www."), ".com"), ".org") // "google.com" means google
	brand, ok := brands[name]
	if page != 1 || !ok {
		return kept
	}
	address := brand[1]
	if d := brandsDE[name]; de && d != "" {
		address = d
	}
	u, err := url.Parse(address)
	if err != nil {
		return kept
	}
	out := []result{{URL: address, Title: brand[0], Host: u.Hostname(), Description: "The official website of " + brand[0] + "."}}
	same := func(raw string) string {
		return strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://"), "www."), "/")
	}
	for _, r := range kept {
		if same(r.URL) != same(address) {
			out = append(out, r)
		}
	}
	return out
}
