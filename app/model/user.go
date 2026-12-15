package model

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	ID       bson.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Email    string        `json:"email" bson:"email" binding:"required,email"`
	Username string        `json:"username" bson:"username" binding:"required"`
	Password string        `json:"password,omitempty" bson:"password" binding:"required,min=8"`
	Role     UserRole      `json:"role,omitempty" bson:"role,omitempty"`
	IsActive bool          `json:"isactive" bson:"isactive"`
}

type UserRole string

const (
	Standard UserRole = "Standard"
	Admin    UserRole = "Admin"
)
