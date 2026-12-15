package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IUserRepository interface {
	CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByID(ctx context.Context, userID string) (*model.User, error)
	ListUsers(ctx context.Context) ([]*model.User, error)
	SetActive(ctx context.Context, userID string, active bool) (*model.User, error)
	SetRole(ctx context.Context, userID string, role model.UserRole) error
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

func (ur *UserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	return ur.findOne(ctx, bson.D{{Key: "username", Value: username}})
}

func (ur *UserRepository) FindByID(ctx context.Context, userID string) (*model.User, error) {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}
	return ur.findOne(ctx, bson.D{{Key: "_id", Value: id}})
}

func (ur *UserRepository) findOne(ctx context.Context, filter bson.D) (*model.User, error) {
	user := &model.User{}
	err := ur.userCollection.FindOne(ctx, filter).Decode(user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (ur *UserRepository) ListUsers(ctx context.Context) ([]*model.User, error) {
	cursor, err := ur.userCollection.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	users := []*model.User{}
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (ur *UserRepository) SetActive(ctx context.Context, userID string, active bool) (*model.User, error) {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: id", apperr.ErrInvalidInput)
	}
	var user model.User
	err = ur.userCollection.FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "isactive", Value: active}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepository) SetRole(ctx context.Context, userID string, role model.UserRole) error {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("%w: id", apperr.ErrInvalidInput)
	}
	result, err := ur.userCollection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "role", Value: role}}}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
