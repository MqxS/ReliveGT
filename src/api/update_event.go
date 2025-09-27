package api

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/sessions"
	"PhotoNotes/src/structs"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func UpdateEvent(w http.ResponseWriter, r *http.Request) {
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

	var editedEvent structs.Event
	if err = json.NewDecoder(r.Body).Decode(&editedEvent); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	eventIDStr := mux.Vars(r)["id"]
	eventIDStr = strings.TrimPrefix(eventIDStr, `ObjectID("`)
	eventIDStr = strings.TrimSuffix(eventIDStr, `")`)
	eventID, err := bson.ObjectIDFromHex(eventIDStr)
	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}
	event, err := datastore.GetEventByID(eventID)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	if user.ID != event.Owner {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	event.Title = strings.TrimSpace(editedEvent.Title)

	event.Summary = make([]string, len(editedEvent.Summary))
	for i := range editedEvent.Summary {
		event.Summary[i] = strings.TrimSpace(editedEvent.Summary[i])
	}

	event.Tags = make([]string, len(editedEvent.Tags))
	for i := range editedEvent.Tags {
		event.Tags[i] = strings.TrimSpace(editedEvent.Tags[i])
	}

	err = datastore.UpdateEvent(event)
	if err != nil {
		http.Error(w, "Failed to add event", http.StatusInternalServerError)
		return
	}
}
