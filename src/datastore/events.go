package datastore

import (
	"PhotoNotes/src/structs"
	"errors"
	"math/rand"
	"time"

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
	if event.Title == "" || event.Summary == "" {
		return errors.New("missing fields")
	}

	event.ID = getNextEventID()
	event.Date = time.Now().Format("2006-01-02 15:04:05")

	_, err := GetConn().Database("PhotoNotes").Collection("events").InsertOne(nil, event)
	if err != nil {
		return err
	}

	return nil
}

func GetEventByID(id bson.ObjectID) (structs.Event, error) {
	var event structs.Event
	err := GetConn().Database("PhotoNotes").Collection("events").FindOne(nil, map[string]bson.ObjectID{"_id": id}).Decode(&event)
	if err != nil {
		return structs.Event{}, errors.New("event not found")
	}
	return event, nil
}

func GetEvents() ([]structs.Event, error) {
	cursor, err := GetConn().Database("PhotoNotes").Collection("events").Find(nil, map[string]interface{}{})
	if err != nil {
		return []structs.Event{}, err
	}
	var events []structs.Event
	if err = cursor.All(nil, &events); err != nil {
		return []structs.Event{}, err
	}
	return events, nil
}

func UpdateEvent(event structs.Event) error {
	if event.Title == "" || event.Summary == "" {
		return errors.New("missing fields")
	}

	res, err := GetConn().Database("PhotoNotes").Collection("events").ReplaceOne(nil, map[string]bson.ObjectID{"_id": event.ID}, event)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("event not found")
	}
	return nil
}

func RemoveEvent(id bson.ObjectID) error {
	res, err := GetConn().Database("PhotoNotes").Collection("events").DeleteOne(nil, map[string]bson.ObjectID{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("event not found")
	}
	return nil
}
