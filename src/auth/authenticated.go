package auth

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/structs"

	sessions2 "github.com/gorilla/sessions"
)

func Authenticated(session *sessions2.Session) bool {
	token, ok := session.Values["token"].(string)
	if !ok || token == "" {
		return false
	}

	email, ok := session.Values["email"].(string)
	if !ok || email == "" {
		return false
	}

	user, err := datastore.GetUserBySessionToken(email, token)
	if err != nil || user == (structs.User{}) {
		return false
	}

	return true
}
