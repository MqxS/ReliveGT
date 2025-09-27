package structs

import "go.mongodb.org/mongo-driver/v2/bson"

type Event struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Owner      bson.ObjectID `bson:"owner" json:"owner"`
	Title      string        `bson:"title" json:"title"`
	Date       string        `bson:"date" json:"date"`
	Type       string        `bson:"type" json:"type"`
	Summary    string        `bson:"summary" json:"summary"`
	Actions    []string      `bson:"actions" json:"actions"`
	Tags       []string      `bson:"tags" json:"tags"`
	JoinedTags string        `bson:"joined_tags" json:"joined_tags"`
}
