// Package auth handles passwords, session tokens and social logins.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	memory  = 19 * 1024 // KiB
	passes  = 2
	threads = 1
	keyLen  = 32
)

// Hashing is memory-hungry on purpose, so only a few run at once.
var hashing = make(chan struct{}, 4)

func derive(password string, salt []byte, t, m uint32, p uint8) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, t, m, p, keyLen)
}

func HashPassword(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, passes, threads,
		b64(salt), b64(derive(password, salt, passes, memory, threads)))
}

var dummy = HashPassword("dummy")

// CheckPassword takes the same time when hash is empty (unknown user, or an
// account without a password), so it does not reveal which names exist.
func CheckPassword(hash, password string) bool {
	known := hash != ""
	if !known {
		hash = dummy
	}
	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	same := subtle.ConstantTimeCompare(derive(password, salt, t, m, p), want) == 1
	return same && known
}

// NewToken returns a random secret and the hash to store for it.
func NewToken() (token, hash string) {
	token = rand.Text()
	return token, HashToken(token)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

var username = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}_.-]{2,29}$`)

func ValidUsername(s string) bool { return username.MatchString(s) }

func ValidPassword(s string) bool {
	return utf8.RuneCountInString(s) >= 8 && len(s) <= 256
}

// Usernames suggests free-to-try names for a new social account.
func Usernames(from string) []string {
	base := strings.Trim(regexp.MustCompile(`[^\p{L}\p{N}_.-]+`).ReplaceAllString(from, "_"), "_.-")
	if r := []rune(base); len(r) > 24 {
		base = string(r[:24])
	}
	names := []string{}
	if ValidUsername(base) {
		names = append(names, base)
	} else {
		base = "player"
	}
	for range 5 {
		names = append(names, base+"_"+strings.ToLower(rand.Text()[:5]))
	}
	return names
}
