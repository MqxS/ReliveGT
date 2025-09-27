package structs

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email           string        `bson:"email" json:"email"`
	Password        string        `bson:"password" json:"password"`
	SessionToken    string        `bson:"session_token" json:"session_token"`
	SessionCreation int64         `bson:"session_creation" json:"session_creation"`
}
