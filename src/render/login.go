package render

import (
	"PhotoNotes/src/auth"
	"PhotoNotes/src/sessions"
	"html/template"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles(
		"./dist/template/global/head.gohtml",
		"./dist/template/global/scripts.gohtml",
		"./dist/template/login.gohtml",
	)
	if err != nil {
		panic(err)
	}

	session, err := sessions.Store.Get(r, "sessions")
	if err != nil {
		http.Error(w, "Failed to get session", http.StatusInternalServerError)
	}

	if auth.Authenticated(session) {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	err = t.ExecuteTemplate(w, "login", struct{}{})
	if err != nil {
		panic(err)
	}
}
