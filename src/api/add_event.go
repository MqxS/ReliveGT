package api

import (
	"PhotoNotes/src/datastore"
	"PhotoNotes/src/structs"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type actionStruct struct {
	Title string `json:"title"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`
}

type eventStruct struct {
	ID            bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	Owner         bson.ObjectID  `bson:"owner" json:"owner"`
	Title         string         `bson:"title" json:"title"`
	Date          string         `bson:"date" json:"date"`
	Type          string         `bson:"type" json:"type"`
	Summary       []string       `bson:"summary" json:"summary"`
	Actions       []actionStruct `bson:"actions" json:"actions"`
	Tags          []string       `bson:"tags" json:"tags"`
	JoinedTags    string         `bson:"joined_tags" json:"joined_tags"`
	JoinedSummary string         `bson:"joined_summary" json:"joined_summary"`
}

func AddEvent(w http.ResponseWriter, r *http.Request) {
	userIDStr := mux.Vars(r)["id"]
	userID, err := bson.ObjectIDFromHex(userIDStr)
	user, err := datastore.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var decodedEvent eventStruct
	err = json.NewDecoder(r.Body).Decode(&decodedEvent)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	event := structs.Event{
		Owner:   user.ID,
		Title:   strings.TrimSpace(decodedEvent.Title),
		Type:    strings.TrimSpace(decodedEvent.Type),
		Summary: make([]string, len(decodedEvent.Summary)),
		Actions: make([]structs.Action, len(decodedEvent.Actions)),
		Tags:    make([]string, len(decodedEvent.Tags)),
	}

	if !strings.EqualFold(event.Type, "moment") && !strings.EqualFold(event.Type, "experience") {
		http.Error(w, "Invalid event type", http.StatusBadRequest)
		return
	}

	for i := range decodedEvent.Summary {
		event.Summary[i] = strings.TrimSpace(decodedEvent.Summary[i])
	}

	for i := range decodedEvent.Actions {
		startTime := time.Unix(decodedEvent.Actions[i].Start, 0)
		endTime := time.Unix(decodedEvent.Actions[i].End, 0)

		event.Actions[i] = structs.Action{
			Title:          strings.TrimSpace(decodedEvent.Actions[i].Title),
			Start:          startTime,
			End:            endTime,
			StartFormatted: startTime.Format("2006-01-02 15:04"),
			EndFormatted:   endTime.Format("2006-01-02 15:04"),
		}
	}

	for i := range decodedEvent.Tags {
		event.Tags[i] = strings.TrimSpace(decodedEvent.Tags[i])
	}

	err = datastore.AddEvent(event)
	if err != nil {
		http.Error(w, "Failed to add event", http.StatusInternalServerError)
		return
	}
}
