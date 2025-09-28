package api

import (
	"PhotoNotes/src/datastore"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func formatICSDate(time time.Time) string {
	return time.UTC().Format("20060102T150405Z")
}

func GetCalender(w http.ResponseWriter, r *http.Request) {
	userIDStr := mux.Vars(r)["id"]
	userID, err := bson.ObjectIDFromHex(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	exists, err := datastore.DoesUserIDExist(userID)
	if err != nil || !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	events, err := datastore.GetEventsForUser(userID)
	if err != nil {
		http.Error(w, "Could not fetch events", http.StatusInternalServerError)
		return
	}

	ics := "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//PhotoNotes//EN\n"

	for _, event := range events {
		for _, action := range event.Actions {
			startTime := formatICSDate(action.Start)
			endTime := formatICSDate(action.End)

			ics += fmt.Sprintf(`BEGIN:VEVENT
UID:%s-%s@photonotes
DTSTAMP:%s
DTSTART:%s
DTEND:%s
SUMMARY:%s
DESCRIPTION:From event: %s
END:VEVENT
`, event.ID.Hex(), action.Title, formatICSDate(time.Now()), startTime, endTime, action.Title, event.Title)
		}
	}

	ics += "END:VCALENDAR"

	w.Header().Set("Content-Type", "text/calendar")
	w.Header().Set("Content-Disposition", `attachment; filename="calendar.ics"`)
	_, _ = w.Write([]byte(ics))
}
