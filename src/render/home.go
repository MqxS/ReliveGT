package render

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/structs"
	"html/template"
	"net/http"
	"strings"
)

func Home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles(
		"./dist/template/global/head.gohtml",
		"./dist/template/global/scripts.gohtml",
		"./dist/template/home.gohtml",
	)
	if err != nil {
		panic(err)
	}

	events, err := datastore.GetEvents()
	if err != nil {
		http.Error(w, "Failed to retrieve events", http.StatusInternalServerError)
		return
	}

	for i := range events {
		events[i].JoinedTags = strings.Join(events[i].Tags, ",")
	}

	err = t.ExecuteTemplate(w, "home", struct {
		Events []structs.Event
	}{
		Events: events,
	})
	if err != nil {
		panic(err)
	}
}
