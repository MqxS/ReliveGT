package api

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/sessions"
	"PhotoNotes/src/structs"
	"PhotoNotes/src/util"
	"encoding/json"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	var request structs.User
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := datastore.GetUserByEmail(request.Email)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	passwordMatches, err := util.VerifyPassword(request.Password, user.Password)
	if !passwordMatches || err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := sessions.GenerateSessionToken()
	if err != nil {
		http.Error(w, "Failed to generate session token", http.StatusInternalServerError)
		return
	}

	session, _ := sessions.Store.Get(r, "sessions")
	session.Values["email"] = request.Email
	session.Values["token"] = token
	if err = session.Save(r, w); err != nil {
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	user.SessionToken = token
	user.SessionCreation = util.GetCurrentTimestamp()
	if err = datastore.UpdateUserSession(user.ID, token, user.SessionCreation); err != nil {
		http.Error(w, "Failed to update user session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(structs.APIResponse{Message: "Login successful"})
	if err != nil {
		return
	}
}
