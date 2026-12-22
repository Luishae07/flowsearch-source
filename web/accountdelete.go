package main

// Deleting an account. All three kinds ask for the password again and remove the login for good:
//   * API-key account (/account): the account line and its keys.
//   * Earth account (earth.flowsearch.org): the account line; its 3D models stay, with the name taken off them.
//   * Flowforum account: see ffDeleteAccount; posts stay under "[deleted]", a name nobody can register.

import (
	"bufio"
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const deletedName = "[deleted]"

// acctDropLine writes the accounts file again without one account; same says how names are compared.
func acctDropLine(file string, same func(string) bool) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var keep bytes.Buffer
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		var a acctRec
		if json.Unmarshal(sc.Bytes(), &a) == nil && same(a.U) {
			continue
		}
		keep.Write(sc.Bytes())
		keep.WriteByte('\n')
	}
	if err := os.WriteFile(file+".tmp", keep.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

func accountDelete(w http.ResponseWriter, r *http.Request) {
	user := acctUser(r)
	if r.Method != http.MethodPost || user == "" || subtle.ConstantTimeCompare([]byte(r.FormValue("csrf")), []byte(acctCSRF(user))) != 1 {
		acctGo(w, r, "Please log in first.")
		return
	}
	if wmLimited(r, 30) || !acctCheck(user, r.FormValue("password")) {
		acctGo(w, r, "Wrong password. Nothing was deleted.")
		return
	}
	acctMu.Lock()
	defer acctMu.Unlock()
	keys, err := acctKeysLoad()
	if err == nil {
		rest := keys[:0]
		for _, k := range keys {
			if k.User != user {
				rest = append(rest, k)
			}
		}
		err = acctKeysSave(rest)
		acctIdx, acctIdxMod, acctIdxAt = map[string]*acctKey{}, acctIdxAt.AddDate(-100, 0, 0), acctIdxAt.AddDate(-100, 0, 0) // read the keys again
	}
	if err == nil {
		err = acctDropLine(acctFile, func(u string) bool { return u == user })
	}
	if err != nil {
		acctGo(w, r, "The account could not be deleted. Please write to the address in the Impressum.")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "acct", Value: "", Path: "/account", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	acctGo(w, r, "The account and its keys are deleted.")
}

func apiEarthDelete(w http.ResponseWriter, r *http.Request) {
	if !modelsCORS(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		earthErr(w, r, 405, "POST only")
		return
	}
	user, ok := earthTokenUser(apiKeyOf(r))
	if !ok {
		earthErr(w, r, 401, "not logged in")
		return
	}
	var in map[string]string
	json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in)
	if wmLimited(r, 30) {
		earthErr(w, r, 429, "too many tries; please wait")
		return
	}
	if _, good := earthCheck(user, in["password"]); !good {
		earthErr(w, r, 401, "wrong password; nothing was deleted")
		return
	}
	earthMu.Lock()
	err := acctDropLine(earthAcctFile, func(u string) bool { return strings.EqualFold(u, user) })
	earthMu.Unlock()
	if err != nil {
		earthErr(w, r, 500, "the account could not be deleted")
		return
	}
	mdMu.Lock()
	mdLoadAll()
	for _, d := range mdAll {
		changed := false
		if strings.EqualFold(d.Owner, user) {
			d.Owner, changed = deletedName, true
		}
		for i := range d.Revs {
			if strings.EqualFold(d.Revs[i].By, user) {
				d.Revs[i].By, changed = deletedName, true
			}
		}
		if changed {
			mdSave(d)
		}
	}
	mdMu.Unlock()
	earthJSON(w, r, map[string]any{"deleted": true}, 200)
}

// ffDeleteAccount empties a forum account (ffMu held): no name, no password, no logins, no votes on record.
func ffDeleteAccount(s *ffState, id int) {
	for i := range s.Users {
		if s.Users[i].ID == id {
			s.Users[i].Name, s.Users[i].Hash, s.Users[i].Salt, s.Users[i].Banned = deletedName, "", "", true
		}
	}
	for k, se := range s.Sessions {
		if se.User == id {
			delete(s.Sessions, k)
		}
	}
	for k := range s.Votes {
		if strings.HasPrefix(k, strconv.Itoa(id)+"|") {
			delete(s.Votes, k)
		}
	}
}

func init() {
	http.HandleFunc("/account/delete", accountDelete)
	http.HandleFunc("/api/v1/earth/delete", apiEarthDelete)
}
