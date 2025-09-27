package structs

import "go.mongodb.org/mongo-driver/v2/bson"

type Event struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string        `bson:"title" json:"title"`
	Description string        `bson:"description" json:"description"`
	Date        string        `bson:"date" json:"date"`
}
