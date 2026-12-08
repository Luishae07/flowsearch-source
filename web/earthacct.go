package main

// Accounts for the earth (earth.flowsearch.org): a name and a password, no email address. They are separate from the API-key accounts of /account:
// their own file (earth-accounts.jsonl), the same salted and slow password hashing. Signing up and logging in give a token (30 days) that the
// earth keeps in the browser and sends as "Authorization: Bearer ea1...."; it is a signed text (name|expiry|signature), nothing is stored for it.
// They are used to upload and edit community 3D models (models.go).
//
//	POST /api/v1/earth/signup   {"name":"...","password":"..."}  -> {"name":..., "token":...}
//	POST /api/v1/earth/login    {"name":"...","password":"..."}  -> {"name":..., "token":...}
//	GET  /api/v1/earth/me       (with the token)                  -> {"name":...}
// Limits: one new account a day and three in all from one address (a hash of the address is kept, never the address); ten wrong passwords in ten
// minutes from one address block logins from it for a while.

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
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	earthAcctFile = fsData + "/earth-accounts.jsonl"
	earthMu       sync.Mutex
	earthNameRe   = regexp.MustCompile(`^[A-Za-z0-9_-]{3,24}$`)
	earthFails    = map[string][]int64{}
)

func earthFind(name string) *acctRec {
	f, err := os.Open(earthAcctFile)
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var a acctRec
		if json.Unmarshal(sc.Bytes(), &a) == nil && strings.EqualFold(a.U, name) {
			return &a
		}
	}
	return nil
}

func earthCreate(name, pw, ih string) error {
	earthMu.Lock()
	defer earthMu.Unlock()
	if earthFind(name) != nil || acctFind(name) != nil {
		return errors.New("that name is taken")
	}
	day, total := 0, 0
	if f, err := os.Open(earthAcctFile); err == nil {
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
	if day >= 1 {
		return errors.New("only 1 account a day can be made from one address")
	}
	if total >= 3 {
		return errors.New("at most 3 accounts can be made from one address")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	b, _ := json.Marshal(acctRec{U: name, S: base64.RawStdEncoding.EncodeToString(salt), H: base64.RawStdEncoding.EncodeToString(pbkdf2([]byte(pw), salt, pbkdfRounds)), T: time.Now().Unix(), I: ih})
	f, err := os.OpenFile(earthAcctFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	f.Write(append(b, '\n'))
	return nil
}

func earthCheck(name, pw string) (string, bool) {
	a := earthFind(name)
	salt, want := make([]byte, 16), make([]byte, 32)
	if a != nil {
		salt, _ = base64.RawStdEncoding.DecodeString(a.S)
		want, _ = base64.RawStdEncoding.DecodeString(a.H)
	}
	got := pbkdf2([]byte(pw), salt, pbkdfRounds) // computed even for an unknown name, so the time does not give it away
	if a != nil && subtle.ConstantTimeCompare(got, want) == 1 {
		return a.U, true
	}
	return "", false
}

func earthMac(msg string) string {
	m := hmac.New(sha256.New, secretKey())
	m.Write([]byte("earth-token:" + msg))
	return hex.EncodeToString(m.Sum(nil))
}

func earthToken(name string) string {
	msg := name + "|" + strconv.FormatInt(time.Now().Add(30*24*time.Hour).Unix(), 10)
	return "ea1." + base64.RawURLEncoding.EncodeToString([]byte(msg)) + "." + earthMac(msg)
}

// earthTokenUser: the account name in a valid, unexpired token
func earthTokenUser(tok string) (string, bool) {
	p := strings.Split(tok, ".")
	if len(p) != 3 || p[0] != "ea1" {
		return "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(p[1])
	if err != nil {
		return "", false
	}
	msg := string(raw)
	if subtle.ConstantTimeCompare([]byte(earthMac(msg)), []byte(p[2])) != 1 {
		return "", false
	}
	i := strings.LastIndex(msg, "|")
	if i < 0 {
		return "", false
	}
	exp, err := strconv.ParseInt(msg[i+1:], 10, 64)
	if err != nil || exp < time.Now().Unix() {
		return "", false
	}
	name := msg[:i]
	if a := earthFind(name); a == nil {
		return "", false
	} else {
		return a.U, true
	}
}

func earthJSON(w http.ResponseWriter, r *http.Request, v any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func earthErr(w http.ResponseWriter, r *http.Request, status int, msg string) {
	earthJSON(w, r, map[string]any{"error": map[string]string{"message": msg}}, status)
}

func earthBody(r *http.Request) (name, pw string, ok bool) {
	var in struct{ Name, Password string }
	in.Name = ""
	var raw map[string]string
	if json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&raw) != nil {
		return "", "", false
	}
	return strings.TrimSpace(raw["name"]), raw["password"], true
}

func apiEarthSignup(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		earthErr(w, r, 405, "POST only")
		return
	}
	name, pw, ok := earthBody(r)
	if !ok || !earthNameRe.MatchString(name) {
		earthErr(w, r, 400, "the name needs 3 to 24 letters, digits, _ or -")
		return
	}
	if len(pw) < 8 || len(pw) > 200 {
		earthErr(w, r, 400, "the password needs at least 8 characters")
		return
	}
	if adultText(name) {
		earthErr(w, r, 400, "that name is not allowed")
		return
	}
	if err := earthCreate(name, pw, acctAddrHash(clientIP(r))); err != nil {
		earthErr(w, r, 400, err.Error())
		return
	}
	earthJSON(w, r, map[string]any{"name": name, "token": earthToken(name)}, 201)
}

func apiEarthLogin(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		earthErr(w, r, 405, "POST only")
		return
	}
	ah := acctAddrHash(clientIP(r))
	now := time.Now().Unix()
	earthMu.Lock()
	recent := earthFails[ah][:0]
	for _, t := range earthFails[ah] {
		if now-t < 600 {
			recent = append(recent, t)
		}
	}
	earthFails[ah] = recent
	blocked := len(recent) >= 10
	earthMu.Unlock()
	if blocked {
		earthErr(w, r, 429, "too many wrong passwords; try again in a few minutes")
		return
	}
	name, pw, ok := earthBody(r)
	user, good := earthCheck(name, pw)
	if !ok || !good {
		earthMu.Lock()
		earthFails[ah] = append(earthFails[ah], now)
		earthMu.Unlock()
		earthErr(w, r, 401, "wrong name or password")
		return
	}
	earthJSON(w, r, map[string]any{"name": user, "token": earthToken(user)}, 200)
}

func apiEarthMe(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	u, ok := earthTokenUser(apiKeyOf(r))
	if !ok {
		earthErr(w, r, 401, "not logged in")
		return
	}
	earthJSON(w, r, map[string]any{"name": u}, 200)
}

func init() {
	http.HandleFunc("/api/v1/earth/signup", apiEarthSignup)
	http.HandleFunc("/api/v1/earth/login", apiEarthLogin)
	http.HandleFunc("/api/v1/earth/me", apiEarthMe)
	_ = fmt.Sprint
}
