package middleware

import (
	"PhotoNotes/src/auth"
	"PhotoNotes/src/sessions"
	"net/http"
)

func Authenticated(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := sessions.Store.Get(r, "sessions")
		if err != nil {
			http.Error(w, "Failed to get session", http.StatusInternalServerError)
			return
		}

		if auth.Authenticated(session) {
			h.ServeHTTP(w, r)
			return
		} else {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
	})
}
