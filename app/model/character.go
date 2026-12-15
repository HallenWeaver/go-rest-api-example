package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Character struct {
	ID      bson.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	OwnerID string        `json:"ownerid,omitempty" bson:"ownerid,omitempty"`
	Name    string        `json:"name" bson:"name,omitempty" binding:"required"`
	// Age is a pointer so an omitted value is rejected. Zero is a valid age.
	Age *int `json:"age" bson:"age" binding:"required,gte=0"`
}

// CharacterPage is one sorted page of a caller's characters.
// Next is the id to pass as "after" when another page exists.
type CharacterPage struct {
	Characters []*Character `json:"characters"`
	Next       string       `json:"next,omitempty"`
}
