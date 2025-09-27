package datastore

import (
	"PhotoNotes/src/structs"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// doesEventIDExist TODO: Do I need to add contexts here to timeout and not hang?
func doesUserIDExist(id bson.ObjectID) (bool, error) {
	count, err := GetConn().Database("PhotoNotes").
		Collection("users").CountDocuments(nil, map[string]bson.ObjectID{"_id": id})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func doesUserWithEmailExist(email string) (bool, error) {
	count, err := GetConn().Database("PhotoNotes").
		Collection("users").CountDocuments(nil, map[string]string{"email": email})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func GetUserByEmail(email string) (structs.User, error) {
	var user structs.User
	err := GetConn().Database("PhotoNotes").Collection("users").FindOne(nil, map[string]string{"email": email}).Decode(&user)
	if err != nil {
		return structs.User{}, errors.New("user not found")
	}
	return user, nil
}

func GetUserByID(id bson.ObjectID) (structs.User, error) {
	var user structs.User
	err := GetConn().Database("PhotoNotes").Collection("users").FindOne(nil, map[string]bson.ObjectID{"_id": id}).Decode(&user)
	if err != nil {
		return structs.User{}, errors.New("user not found")
	}
	return user, nil
}

func AddUser(user structs.User) error {
	if user.Password == "" || user.Email == "" {
		return errors.New("missing fields")
	}

	user.ID = bson.NewObjectID()

	emailExists, err := doesUserWithEmailExist(user.Email)
	if err != nil || emailExists {
		return errors.New("user with this email already exists")
	}

	_, err = GetConn().Database("PhotoNotes").Collection("users").InsertOne(nil, user)
	if err != nil {
		return err
	}

	return nil
}
