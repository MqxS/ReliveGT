package api

import (
	"PhotoNotes/src/sessions"
	"PhotoNotes/src/structs"
	"encoding/json"
	"net/http"
)

func Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := sessions.Store.Get(r, "sessions")

	session.Options.MaxAge = -1
	session.Values["email"] = ""
	session.Values["token"] = ""
	err := session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(structs.APIResponse{Message: "Log Out Successful"})
	if err != nil {
		return
	}
}
