package datastore

import (
	"PhotoNotes/src/structs"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func GetUserBySessionToken(email, token string) (structs.User, error) {
	var user structs.User
	err := GetConn().Database("PhotoNotes").Collection("users").FindOne(nil, map[string]string{"email": email, "session_token": token}).Decode(&user)
	if err != nil {
		return structs.User{}, errors.New("user not found")
	}

	sessionTime := time.Unix(user.SessionCreation, 0)
	if time.Since(sessionTime) > 7*24*time.Hour {
		return structs.User{}, errors.New("session expired")
	}

	return user, nil
}

func UpdateUserSession(id bson.ObjectID, token string, tokenCreation int64) error {
	_, err := GetConn().Database("PhotoNotes").Collection("users").UpdateOne(nil, map[string]bson.ObjectID{"_id": id},
		map[string]interface{}{
			"$set": map[string]interface{}{
				"session_token":    token,
				"session_creation": tokenCreation,
			},
		})
	if err != nil {
		return err
	}
	return nil
}
