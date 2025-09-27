package structs

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Action struct {
	Title          string    `json:"title"`
	Start          time.Time `json:"start"`
	End            time.Time `json:"end"`
	StartFormatted string    `json:"start_formatted"`
	EndFormatted   string    `json:"end_formatted"`
}

type Event struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Owner         bson.ObjectID `bson:"owner" json:"owner"`
	Title         string        `bson:"title" json:"title"`
	Date          string        `bson:"date" json:"date"`
	Type          string        `bson:"type" json:"type"`
	Summary       []string      `bson:"summary" json:"summary"`
	Actions       []Action      `bson:"actions" json:"actions"`
	Tags          []string      `bson:"tags" json:"tags"`
	JoinedTags    string        `bson:"joined_tags" json:"joined_tags"`
	JoinedSummary string        `bson:"joined_summary" json:"joined_summary"`
}
