package main

// /account: accounts for API keys (not the webmaster tools; those have accounts of their own). An account makes API keys, up to 10 at once; a key gives
// 10,000 requests a minute on /api/v1 instead of 60 for an address (apikeys.go).
//   * to make it hard to collect accounts: 1 account a day and 3 in all can be made from one address (a salted hash of the address is stored with the
//     account, never the address), and there is no sign-out button, so signing out and signing up again is not part of the page. The login lasts 30 days.
//   * accounts are in api-accounts.jsonl (a name, a salt and a PBKDF2 hash of the password, the date, the address hash); the keys are in api-keys.enc,
//     encrypted (AES-256-GCM, see apikeys.go), and only as hashes. A key is shown once, when it is made.

import (
	"bufio"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	acctFile     = fsData + "/api-accounts.jsonl"
	acctKeysFile = fsData + "/api-keys.enc"
	acctMu       sync.Mutex
)

const (
	acctPerAddressPerDay = 1  // accounts one address may make in 24 hours
	acctPerAddressTotal  = 3  // accounts one address may make in all
	acctMaxKeys          = 10 // keys an account may hold at once
)

type acctRec struct {
	U string `json:"u"`
	S string `json:"s"`
	H string `json:"h"`
	T int64  `json:"t"`
	I string `json:"i,omitempty"`
}

type acctKey struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Hash    string `json:"hash"`
	Prefix  string `json:"prefix"`
	Label   string `json:"label"`
	Created int64  `json:"created"`
	Revoked bool   `json:"revoked,omitempty"`
}

// acctAddrHash: a hash of an address with a secret salt, so the address itself is never stored.
func acctAddrHash(ip string) string {
	p := fsSecrets + "/account_ip_salt"
	salt, err := os.ReadFile(p)
	if err != nil || len(salt) < 32 {
		b := make([]byte, 32)
		rand.Read(b)
		salt = []byte(hex.EncodeToString(b))
		os.WriteFile(p, salt, 0o600)
	}
	h := sha256.Sum256(append(append([]byte{}, salt...), []byte("|"+ip)...))
	return hex.EncodeToString(h[:])[:24]
}

func acctFind(name string) *acctRec {
	f, err := os.Open(acctFile)
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var a acctRec
		if json.Unmarshal(sc.Bytes(), &a) == nil && a.U == name {
			return &a
		}
	}
	return nil
}

func acctCreate(name, pw, ih string) error {
	acctMu.Lock()
	defer acctMu.Unlock()
	if acctFind(name) != nil || earthFind(name) != nil { // earth accounts (earthacct.go) share the name space, so nobody can pose as someone else
		return errors.New("that name is taken")
	}
	day, total := 0, 0
	if f, err := os.Open(acctFile); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var a acctRec
			if json.Unmarshal(sc.Bytes(), &a) == nil && a.I == ih {
				total++
				if time.Since(time.Unix(a.T, 0)) < 24*time.Hour {
					day++
				}
			}
		}
		f.Close()
	}
	if day >= acctPerAddressPerDay {
		return fmt.Errorf("only %d account a day can be made from one address", acctPerAddressPerDay)
	}
	if total >= acctPerAddressTotal {
		return fmt.Errorf("at most %d accounts can be made from one address", acctPerAddressTotal)
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	b, _ := json.Marshal(acctRec{U: name, S: base64.RawStdEncoding.EncodeToString(salt), H: newPasswordHash(pw, salt), T: time.Now().Unix(), I: ih})
	f, err := os.OpenFile(acctFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	f.Write(append(b, '\n'))
	return nil
}

func acctCheck(name, pw string) bool {
	a := acctFind(name)
	if a == nil {
		return passwordOK(false, pw, "", "")
	}
	return passwordOK(true, pw, a.S, a.H)
}

// ---- the login: a cookie user|expiry|signature, nothing is stored on our side ----

func acctSign(msg string) string {
	m := hmac.New(sha256.New, secretKey())
	m.Write([]byte("account:" + msg))
	return hex.EncodeToString(m.Sum(nil))[:40]
}

func acctSession(w http.ResponseWriter, r *http.Request, user string) {
	exp := time.Now().Add(30 * 24 * time.Hour)
	msg := user + "|" + strconv.FormatInt(exp.Unix(), 10)
	http.SetCookie(w, &http.Cookie{Name: "acct", Value: msg + "|" + acctSign(msg), Path: "/account", Expires: exp, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" || r.Header.Get("Cf-Visitor") != ""})
}

func acctUser(r *http.Request) string {
	c, err := r.Cookie("acct")
	if err != nil {
		return ""
	}
	p := strings.Split(c.Value, "|")
	if len(p) != 3 {
		return ""
	}
	exp, err := strconv.ParseInt(p[1], 10, 64)
	if err != nil || exp < time.Now().Unix() || subtle.ConstantTimeCompare([]byte(acctSign(p[0]+"|"+p[1])), []byte(p[2])) != 1 || acctFind(p[0]) == nil {
		return ""
	}
	return p[0]
}

func acctCSRF(user string) string {
	m := hmac.New(sha256.New, secretKey())
	m.Write([]byte("account-csrf:" + user))
	return hex.EncodeToString(m.Sum(nil))[:32]
}

// ---- the keys (an encrypted file; the index of the valid ones is kept in memory) ----

var (
	acctIdx    = map[string]*acctKey{} // hash -> key
	acctIdxMod time.Time
	acctIdxAt  time.Time
)

func acctKeysLoad() ([]acctKey, error) {
	raw, err := os.ReadFile(acctKeysFile)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := akOpen(raw)
	if err != nil {
		return nil, err
	}
	var list []acctKey
	if err := json.Unmarshal(plain, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func acctKeysSave(list []acctKey) error {
	plain, _ := json.Marshal(list)
	sealed, err := akSeal(plain)
	if err != nil {
		return err
	}
	tmp := acctKeysFile + ".tmp"
	if err := os.WriteFile(tmp, sealed, 0o600); err != nil {
		return err
	}
	acctIdxAt = time.Time{}
	return os.Rename(tmp, acctKeysFile)
}

// apiKeyLookup: the id of a valid key (ok false when the key is not valid or was revoked). The list is read again when the file changed.
func apiKeyLookup(key string) (id string, ok bool) {
	if !strings.HasPrefix(key, "fsk_") || len(key) > 80 {
		return "", false
	}
	acctMu.Lock()
	defer acctMu.Unlock()
	if time.Since(acctIdxAt) > 5*time.Second {
		acctIdxAt = time.Now()
		if st, err := os.Stat(acctKeysFile); err == nil && !st.ModTime().Equal(acctIdxMod) {
			if list, err := acctKeysLoad(); err == nil {
				m := map[string]*acctKey{}
				for i := range list {
					if !list[i].Revoked {
						m[list[i].Hash] = &list[i]
					}
				}
				acctIdx, acctIdxMod = m, st.ModTime()
			} else {
				log.Printf("api keys: %v", err)
			}
		}
	}
	h := sha256.Sum256([]byte(key))
	if k := acctIdx[hex.EncodeToString(h[:])]; k != nil {
		return k.ID, true
	}
	return "", false
}

func acctRand(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func acctMakeKey(user, label string) (string, error) {
	acctMu.Lock()
	defer acctMu.Unlock()
	list, err := acctKeysLoad()
	if err != nil { // a list that cannot be read is never saved over
		log.Printf("api keys: %v", err)
		return "", errors.New("keys cannot be made right now")
	}
	active := 0
	for _, k := range list {
		if k.User == user && !k.Revoked {
			active++
		}
	}
	if active >= acctMaxKeys {
		return "", fmt.Errorf("an account can hold up to %d keys; revoke one first", acctMaxKeys)
	}
	label = strings.TrimSpace(strings.Map(func(c rune) rune {
		if c < 32 || c == 127 {
			return -1
		}
		return c
	}, label))
	if r := []rune(label); len(r) > 40 {
		label = string(r[:40])
	}
	key := "fsk_" + acctRand(20)
	h := sha256.Sum256([]byte(key))
	list = append(list, acctKey{ID: acctRand(5), User: user, Hash: hex.EncodeToString(h[:]), Prefix: key[:10], Label: label, Created: time.Now().Unix()})
	if err := acctKeysSave(list); err != nil {
		return "", errors.New("the key could not be saved")
	}
	return key, nil
}

func acctRevokeKey(user, id string) bool {
	acctMu.Lock()
	defer acctMu.Unlock()
	list, err := acctKeysLoad()
	if err != nil {
		return false
	}
	found := false
	for i := range list {
		if list[i].ID == id && list[i].User == user && !list[i].Revoked {
			list[i].Revoked, found = true, true
		}
	}
	if found {
		acctKeysSave(list)
	}
	return found
}

func acctKeysOf(user string) []acctKey {
	acctMu.Lock()
	defer acctMu.Unlock()
	list, _ := acctKeysLoad()
	var out []acctKey
	for _, k := range list {
		if k.User == user && !k.Revoked {
			out = append(out, k)
		}
	}
	return out
}

// ---- the pages ----

const acctCSS = `<style>
.ac{max-width:860px;margin:0 auto;padding:24px 16px 60px}.ac h1{margin:0 0 6px;font-size:clamp(30px,4.4vw,44px);letter-spacing:-.04em}
.ac .lead{color:var(--dim);font-size:17px;max-width:38em;margin:0 0 18px}.ac h2{font-size:20px;margin:0 0 10px;letter-spacing:-.02em}
.ac .cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:16px}
.ac .card{background:var(--card);border:1px solid var(--line);border-radius:20px;padding:20px 22px;margin:0 0 16px}
.ac label{display:block;font-size:13px;color:var(--dim);margin:12px 0 4px}
.ac input[type=text],.ac input[type=password]{width:100%;box-sizing:border-box;background:var(--bg);border:1px solid var(--line);color:var(--ink);border-radius:12px;padding:11px 14px;font:inherit}
.ac input:focus{outline:none;border-color:var(--acc)}
.ac button.go{margin-top:16px;background:var(--acc);color:var(--acc-ink);border:0;border-radius:99px;padding:11px 24px;font:inherit;font-weight:700;cursor:pointer}
.ac button.rev{background:none;border:1px solid var(--line);color:var(--dim);border-radius:99px;padding:4px 14px;font:inherit;cursor:pointer}.ac button.rev:hover{border-color:#e5484d;color:#e5484d}
.ac .msg{background:color-mix(in srgb,var(--acc) 14%,var(--card));border:1px solid var(--acc);border-radius:14px;padding:11px 16px;margin:0 0 16px}
.ac .newkey{background:var(--bg);border:1px solid var(--acc);border-radius:14px;padding:14px 16px;margin:0 0 16px}.ac .newkey code{display:block;font:15px ui-monospace,Menlo,monospace;word-break:break-all;margin:8px 0;color:var(--ink)}
.ac table{width:100%;border-collapse:collapse;font-size:14.5px}.ac th{text-align:left;font-size:12px;letter-spacing:.07em;text-transform:uppercase;color:var(--dim);padding:0 10px 6px 0}.ac td{padding:9px 10px 9px 0;border-top:1px solid var(--line);vertical-align:middle}
.ac pre{margin:8px 0 0;padding:13px 15px;background:var(--bg);border:1px solid var(--line);border-radius:12px;overflow-x:auto;font:13.5px/1.55 ui-monospace,Menlo,monospace;color:var(--ink)}
.ac small,.ac p.note{color:var(--dim)}
</style>`

func acctPage(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, page("Account - Flowsearch", "", acctCSS+`<div class=ac>`+body+`</div>`))
}

func acctGo(w http.ResponseWriter, r *http.Request, msg string) {
	http.Redirect(w, r, "/account?msg="+url.QueryEscape(msg), http.StatusSeeOther)
}

func accountPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/account" && r.URL.Path != "/account/" {
		http.NotFound(w, r)
		return
	}
	msg := ""
	if m := r.URL.Query().Get("msg"); m != "" {
		msg = `<div class=msg>` + html.EscapeString(m) + `</div>`
	}
	user := acctUser(r)
	if user == "" {
		acctPage(w, `<h1>Account</h1><p class=lead>An account is needed for an API key: 10,000 requests a minute instead of 60. It takes a name and a password. One address can make 1 account a day and 3 in all.</p>`+msg+`
<div class=cards>
<form class=card method=post action=/account/signup><h2>Make an account</h2>
<label for=su>Name (3 to 24 letters, numbers, - or _)</label><input id=su type=text name=user autocomplete=username required>
<label for=sp>Password (at least 8 characters)</label><input id=sp type=password name=password autocomplete=new-password required>
<label for=sp2>Password again</label><input id=sp2 type=password name=password2 autocomplete=new-password required>
<button class=go>Make the account</button></form>
<form class=card method=post action=/account/login><h2>Log in</h2>
<label for=lu>Name</label><input id=lu type=text name=user autocomplete=username required>
<label for=lp>Password</label><input id=lp type=password name=password autocomplete=current-password required>
<button class=go>Log in</button></form></div>
<p class=note>The API is described on <a href="/developers">/developers</a>. Terms of use: <a href="/terms">/terms</a>.</p>`)
		return
	}
	csrf := acctCSRF(user)
	var rows strings.Builder
	for _, k := range acctKeysOf(user) {
		label := k.Label
		if label == "" {
			label = "no label"
		}
		fmt.Fprintf(&rows, `<tr><td><code>%s…</code></td><td>%s</td><td>%s</td><td><form method=post action=/account/keys/revoke onsubmit="return confirm('Revoke this key? Programs that use it stop working.')"><input type=hidden name=csrf value="%s"><input type=hidden name=id value="%s"><button class=rev>Revoke</button></form></td></tr>`,
			html.EscapeString(k.Prefix), html.EscapeString(label), time.Unix(k.Created, 0).Format("2 Jan 2006"), csrf, html.EscapeString(k.ID))
	}
	if rows.Len() == 0 {
		rows.WriteString(`<tr><td colspan=4>No keys yet.</td></tr>`)
	}
	acctPage(w, `<h1>Account</h1><p class=lead>Signed in as <b>`+html.EscapeString(user)+`</b>. The login lasts 30 days.</p>`+msg+`
<div class=card><h2>API keys</h2>
<table><tr><th>Key</th><th>Label</th><th>Made</th><th></th></tr>`+rows.String()+`</table>
<form method=post action=/account/keys/create style="margin-top:14px"><input type=hidden name=csrf value="`+csrf+`">
<label for=kl>Label (optional, what the key is for)</label><input id=kl type=text name=label maxlength=40>
<button class=go>Make a key</button></form>
<p class=note style="margin:12px 0 0">An account can hold up to `+strconv.Itoa(acctMaxKeys)+` keys. A key is shown once, when it is made.</p></div>
<div class=card><h2>Use a key</h2><p class=note style="margin:0">Send it in a header. Each key may make 10,000 requests a minute.</p>
<pre>curl -H "X-API-Key: fsk_…" "https://flowsearch.org/api/v1/search?q=rust&amp;per_page=20"</pre>
<p class=note style="margin:10px 0 0">All endpoints, examples and limits: <a href="/developers">/developers</a>.</p></div>
<div class=card><h2>Delete the account</h2><p class=note style="margin:0 0 8px">The account and all its keys are removed for good.</p>
<form method=post action=/account/delete onsubmit="return confirm('Delete this account and its keys for good?')"><input type=hidden name=csrf value="`+csrf+`">
<label for=dp>Password</label><input id=dp type=password name=password autocomplete=current-password required>
<button class=rev>Delete my account</button></form></div>`)
}

func accountSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/account", http.StatusSeeOther)
		return
	}
	name := strings.ToLower(strings.TrimSpace(r.FormValue("user")))
	pw := r.FormValue("password")
	switch {
	case wmLimited(r, 12):
		acctGo(w, r, "Too many tries from this address. Please wait an hour.")
	case !userRe.MatchString(name):
		acctGo(w, r, "Choose a name of 3 to 24 letters, numbers, - or _.")
	case len(pw) < 8 || len(pw) > 200:
		acctGo(w, r, "The password needs at least 8 characters.")
	case pw != r.FormValue("password2"):
		acctGo(w, r, "The two passwords are different.")
	default:
		if err := acctCreate(name, pw, acctAddrHash(clientIP(r))); err != nil {
			acctGo(w, r, "Could not make the account: "+err.Error()+".")
			return
		}
		acctSession(w, r, name)
		acctGo(w, r, "Welcome, "+name+". The account is ready.")
	}
}

func accountLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/account", http.StatusSeeOther)
		return
	}
	name := strings.ToLower(strings.TrimSpace(r.FormValue("user")))
	if wmLimited(r, 30) || !acctCheck(name, r.FormValue("password")) {
		acctGo(w, r, "Wrong name or password.")
		return
	}
	acctSession(w, r, name)
	http.Redirect(w, r, "/account", http.StatusSeeOther)
}

func accountKeyCreate(w http.ResponseWriter, r *http.Request) {
	user := acctUser(r)
	if r.Method != http.MethodPost || user == "" || subtle.ConstantTimeCompare([]byte(r.FormValue("csrf")), []byte(acctCSRF(user))) != 1 {
		acctGo(w, r, "Please log in first.")
		return
	}
	key, err := acctMakeKey(user, r.FormValue("label"))
	if err != nil {
		acctGo(w, r, "No key was made: "+err.Error()+".")
		return
	}
	// the page that shows the key is the answer itself (no redirect), so the key is never in an address
	csrf := acctCSRF(user)
	_ = csrf
	acctPage(w, `<h1>Account</h1><div class=newkey><b>The new key</b>
<code id=nk>`+html.EscapeString(key)+`</code>
<button class=go type=button style="margin-top:4px" onclick="navigator.clipboard.writeText(document.getElementById('nk').textContent).then(function(){this.textContent='Copied'}.bind(this))">Copy</button>
<p class=note style="margin:10px 0 0">It is shown only this once. Keep it secret: anybody who has it can use the account's 10,000 requests a minute. Send it in the header <code style="display:inline">X-API-Key</code>.</p></div>
<p><a href="/account">Back to the account</a></p>`)
}

func accountKeyRevoke(w http.ResponseWriter, r *http.Request) {
	user := acctUser(r)
	if r.Method != http.MethodPost || user == "" || subtle.ConstantTimeCompare([]byte(r.FormValue("csrf")), []byte(acctCSRF(user))) != 1 {
		acctGo(w, r, "Please log in first.")
		return
	}
	if acctRevokeKey(user, r.FormValue("id")) {
		acctGo(w, r, "The key is revoked.")
	} else {
		acctGo(w, r, "That key was not found.")
	}
}

func init() {
	http.HandleFunc("/account", accountPage)
	http.HandleFunc("/account/", accountPage)
	http.HandleFunc("/account/signup", accountSignup)
	http.HandleFunc("/account/login", accountLogin)
	http.HandleFunc("/account/keys/create", accountKeyCreate)
	http.HandleFunc("/account/keys/revoke", accountKeyRevoke)
}
