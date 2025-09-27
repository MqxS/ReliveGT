package api

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/sessions"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func RemoveEvent(w http.ResponseWriter, r *http.Request) {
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

	if event.Owner != user.ID {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err = datastore.RemoveEvent(eventID)
	if err != nil {
		http.Error(w, "Failed to remove event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
