package sessions

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gorilla/sessions"
)

const sessionTokenLength = 32

var Store = sessions.NewCookieStore([]byte("super-secret-key")) // replace with env var

func init() {
	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 1, // 1 days
		HttpOnly: true,
		Secure:   false, //TODO: set true in production (HTTPS only)
	}
}

func GenerateSessionToken() (string, error) {
	b := make([]byte, sessionTokenLength)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
