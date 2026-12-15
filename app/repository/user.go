package repository

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

const passwordHashCost = 12

type IUserRepository interface {
	CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error)
	LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error)
}

type UserRepository struct {
	userCollection *mongo.Collection
}

func NewUserRepository(client *mongo.Client) (*UserRepository, error) {
	userCollection := client.Database("charDB").Collection("users")
	_, err := userCollection.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create user indexes: %w", err)
	}
	return &UserRepository{userCollection: userCollection}, nil
}

func (ur *UserRepository) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	if _, err := mail.ParseAddress(newUser.Email); err != nil {
		return nil, fmt.Errorf("%w: email: %w", apperr.ErrInvalidInput, err)
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), passwordHashCost)
	if err != nil {
		return nil, err
	}
	newUser.Password = string(hashed)
	newUser.ID = bson.NewObjectID()
	newUser.Role = role
	newUser.IsActive = true

	if _, err := ur.userCollection.InsertOne(ctx, newUser); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperr.ErrConflict
		}
		return nil, err
	}
	return &newUser, nil
}

func (ur *UserRepository) LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error) {
	user := &model.User{}
	err := ur.userCollection.FindOne(ctx, bson.D{{Key: "username", Value: loginUser.Username}}).Decode(user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperr.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginUser.Password)); err != nil {
		return nil, apperr.ErrInvalidCredentials
	}
	return user, nil
}
