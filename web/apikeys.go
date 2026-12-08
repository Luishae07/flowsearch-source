package main

// API keys for /api/v1 are the keys of the accounts of /account (account.go). A request with a valid key is not counted against the address's 60 requests
// a minute; it has a limit of its own: 10,000 a minute for each key.
//   * a key looks like fsk_ followed by letters and digits. It is sent as the header "X-API-Key: <key>" or "Authorization: Bearer <key>" (the query
//     parameter key= works too, but addresses end up in logs, so the headers are better).
//   * the files with keys (api-keys.enc, and the webmaster tools' apikeys.jsonl) hold only hashes and are encrypted (AES-256-GCM) with the master key in
//     the secrets folder; the helpers for that (akSeal, akOpen) are here.
//   * the count of requests is kept in memory, for the current minute only.

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const apiKeyDefaultLimit = 10000

var (
	akMu    sync.Mutex
	akCount = map[string]*struct {
		win int64
		n   int
	}{}
)

// apiKeyOf: the key a request brings ("" if none).
func apiKeyOf(r *http.Request) string {
	if k := strings.TrimSpace(r.Header.Get("X-API-Key")); k != "" {
		return k
	}
	if a := r.Header.Get("Authorization"); len(a) > 7 && strings.EqualFold(a[:7], "bearer ") {
		return strings.TrimSpace(a[7:])
	}
	return strings.TrimSpace(r.URL.Query().Get("key"))
}

// apiKeyCount counts one request against the key's limit for this minute: whether it is allowed, requests left, seconds until the minute ends.
func apiKeyCount(id string) (ok bool, left, reset int) {
	now := time.Now()
	win := now.Unix() / 60
	reset = 60 - int(now.Unix()%60)
	akMu.Lock()
	defer akMu.Unlock()
	c := akCount[id]
	if c == nil || c.win != win {
		c = &struct {
			win int64
			n   int
		}{win: win}
		akCount[id] = c
	}
	if c.n >= apiKeyDefaultLimit {
		return false, 0, reset
	}
	c.n++
	return true, apiKeyDefaultLimit - c.n, reset
}

// The file of keys is encrypted (AES-256-GCM). The master key is /srv/secrets/apikeys_master_key (made on first use, 64 hex characters, root only);
// without it the file cannot be read, so it must be kept in the backups of the secrets folder. Layout: "FSK1", a 12 byte nonce, the sealed text.
const akMagic = "FSK1"

func akMasterKey() ([]byte, error) {
	p := fsSecrets + "/apikeys_master_key"
	if b, err := os.ReadFile(p); err == nil {
		k, err := hex.DecodeString(strings.TrimSpace(string(b)))
		if err != nil || len(k) != 32 {
			return nil, errors.New("the master key of the key file is not valid")
		}
		return k, nil
	}
	k := make([]byte, 32)
	rand.Read(k)
	if err := os.WriteFile(p, []byte(hex.EncodeToString(k)+"\n"), 0o600); err != nil {
		return nil, err
	}
	return k, nil
}

func akGCM() (cipher.AEAD, error) {
	k, err := akMasterKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func akSeal(plain []byte) ([]byte, error) {
	g, err := akGCM()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	rand.Read(nonce)
	out := append([]byte(akMagic), nonce...)
	return g.Seal(out, nonce, plain, []byte(akMagic)), nil
}

// akOpen returns the text of a key file; a file that is not sealed (an older one) is returned as it is.
func akOpen(b []byte) ([]byte, error) {
	if !strings.HasPrefix(string(b), akMagic) {
		return b, nil
	}
	g, err := akGCM()
	if err != nil {
		return nil, err
	}
	n := len(akMagic) + g.NonceSize()
	if len(b) < n {
		return nil, errors.New("the key file is too short")
	}
	plain, err := g.Open(nil, b[len(akMagic):n], b[n:], []byte(akMagic))
	if err != nil {
		return nil, errors.New("the key file cannot be decrypted")
	}
	return plain, nil
}
