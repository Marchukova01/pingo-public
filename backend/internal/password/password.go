package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// The parameters follow OWASP's Argon2id minimum and fit the small test server.
const (
	memory  = 19 * 1024 // KiB
	passes  = 2
	threads = 1
	saltLen = 16
	keyLen  = 32
)

const prefix = "$argon2id$v=19$m=19456,t=2,p=1$"

// Each derivation needs about 19 MiB. Bound concurrent work on the 512 MiB test server.
var derivationSlots = make(chan struct{}, 4)

func derive(value string, salt []byte) []byte {
	derivationSlots <- struct{}{}
	defer func() { <-derivationSlots }()
	return argon2.IDKey([]byte(value), salt, passes, memory, threads, keyLen)
}

func Hash(value string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := derive(value, salt)
	return fmt.Sprintf("%s%s$%s", prefix,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func Verify(value, encoded string) bool {
	if !strings.HasPrefix(encoded, prefix) {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(encoded, prefix), "$")
	if len(parts) != 2 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil || len(salt) != saltLen {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil || len(want) != keyLen {
		return false
	}
	got := derive(value, salt)
	return subtle.ConstantTimeCompare(got, want) == 1
}

// DummyVerify spends roughly the same work when a login name does not exist.
func DummyVerify(value string) {
	salt := []byte("pingo-dummy-salt")
	_ = derive(value, salt)
}
