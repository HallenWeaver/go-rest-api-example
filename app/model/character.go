package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Character struct {
	ID      bson.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	OwnerID string        `json:"ownerid,omitempty" bson:"ownerid,omitempty"`
	Name    string        `json:"name" bson:"name,omitempty" binding:"required"`
	Age     int           `json:"age" bson:"age,omitempty" binding:"gte=0"`
}
