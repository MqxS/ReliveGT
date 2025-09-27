package datastore

import (
	"PhotoNotes/src/structs"
	"errors"
	"math/rand"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func rangeIn(low, hi int) int {
	return low + rand.Intn(hi-low)
}

// doesEventIDExist TODO: Do I need to add contexts here to timeout and not hang?
func doesEventIDExist(id bson.ObjectID) (bool, error) {
	count, err := GetConn().Database("PhotoNotes").
		Collection("events").CountDocuments(nil, map[string]bson.ObjectID{"_id": id})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func getNextEventID() bson.ObjectID {
	randomID := bson.NewObjectID()
	for exists, err := doesEventIDExist(randomID); exists || err != nil; exists, err = doesEventIDExist(randomID) {
		randomID = bson.NewObjectID()
	}
	return randomID
}

func AddEvent(event structs.Event) error {
	if event.Title == "" || event.Description == "" {
		return errors.New("missing fields")
	}

	event.ID = getNextEventID()

	_, err := GetConn().Database("PhotoNotes").Collection("events").InsertOne(nil, event)
	if err != nil {
		return err
	}

	return nil
}
