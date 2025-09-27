package api

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/sessions"
	"PhotoNotes/src/structs"
	"PhotoNotes/src/util"
	"encoding/json"
	"net/http"
)

func Register(w http.ResponseWriter, r *http.Request) {
	var request structs.User
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	hashedPassword, err := util.HashPassword(request.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}
	request.Password = hashedPassword

	token, err := sessions.GenerateSessionToken()
	if err != nil {
		http.Error(w, "Failed to generate session token", http.StatusInternalServerError)
		return
	}

	session, err := sessions.Store.Get(r, "sessions")
	if err != nil {
		http.Error(w, "Failed to get session", http.StatusInternalServerError)
		return
	}

	session.Values["email"] = request.Email
	session.Values["token"] = token
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	request.SessionToken = token
	request.SessionCreation = util.GetCurrentTimestamp()

	err = datastore.AddUser(request)
	if err != nil {
		http.Error(w, "User already exists or DB error", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(structs.APIResponse{Message: "Registration successful"})
	if err != nil {
		return
	}
}
