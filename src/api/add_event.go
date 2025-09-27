package api

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/sessions"
	"PhotoNotes/src/structs"
	"encoding/json"
	"net/http"
	"strings"
)

func AddEvent(w http.ResponseWriter, r *http.Request) {
	session, err := sessions.Store.Get(r, "sessions")
	if err != nil {
		http.Error(w, "Failed to get session", http.StatusInternalServerError)
		return
	}
	email := session.Values["email"].(string)
	user, err := datastore.GetUserByEmail(email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var event structs.Event
	if err = json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	event.Owner = user.ID
	if !strings.EqualFold(event.Type, "moment") && !strings.EqualFold(event.Type, "experience") {
		event.Type = "Task"
	}

	event.Title = strings.TrimSpace(event.Title)
	event.Summary = strings.TrimSpace(event.Summary)
	for i := range event.Tags {
		event.Tags[i] = strings.TrimSpace(event.Tags[i])
	}

	err = datastore.AddEvent(event)
	if err != nil {
		http.Error(w, "Failed to add event", http.StatusInternalServerError)
		return
	}
}
