package render

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/sessions"
	"PhotoNotes/src/structs"
	"html/template"
	"net/http"
	"strings"
)

func Home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./dist/template/home.gohtml")
	if err != nil {
		panic(err)
	}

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

	events, err := datastore.GetEventsForUser(user.ID)
	if err != nil {
		http.Error(w, "Failed to retrieve events", http.StatusInternalServerError)
		return
	}

	for i := range events {
		events[i].JoinedTags = strings.Join(events[i].Tags, ",")
		events[i].JoinedSummary = strings.Join(events[i].Summary, ",")
	}

	err = t.ExecuteTemplate(w, "home", struct {
		Events []structs.Event
		UserID string
	}{
		Events: events,
		UserID: user.ID.Hex(),
	})
	if err != nil {
		panic(err)
	}
}
