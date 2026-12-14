package main

// Password hashing. New accounts use Argon2id (it needs a lot of memory for each guess, so graphics cards and special chips
// gain little); older accounts keep their PBKDF2 hash until the password is next set. A stored hash that starts with
// "argon2id$" is the new kind. Argon2id is the current advice for passwords; it is not about quantum computers (those
// threaten public-key encryption, not a salted, slow password hash).

import (
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

const argonPrefix = "argon2id$"

// at most four hashes at once, each uses 64 MiB
var argonGate = make(chan struct{}, 4)

func argonHash(pw string, salt []byte) []byte {
	argonGate <- struct{}{}
	defer func() { <-argonGate }()
	return argon2.IDKey([]byte(pw), salt, 3, 64*1024, 2, 32)
}

// newPasswordHash is what is stored for a password just chosen.
func newPasswordHash(pw string, salt []byte) string {
	return argonPrefix + base64.RawStdEncoding.EncodeToString(argonHash(pw, salt))
}

// passwordOK checks a password against the stored salt and hash of an account; found is false for a name that does not exist,
// in which case a hash is still computed, so the time does not give away which names exist.
func passwordOK(found bool, pw, saltB64, stored string) bool {
	salt, _ := base64.RawStdEncoding.DecodeString(saltB64)
	if !found {
		argonHash(pw, make([]byte, 16))
		return false
	}
	if strings.HasPrefix(stored, argonPrefix) {
		want, _ := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(stored, argonPrefix))
		return subtle.ConstantTimeCompare(argonHash(pw, salt), want) == 1
	}
	want, _ := base64.RawStdEncoding.DecodeString(stored)
	return subtle.ConstantTimeCompare(pbkdf2([]byte(pw), salt, pbkdfRounds), want) == 1
}
