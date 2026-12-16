package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ICharacterRepository interface {
	FindAllByUser(ctx context.Context, ownerID string, after bson.ObjectID, count int64) ([]*model.Character, error)
	FindByCharacterID(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error)
	CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error)
	UpdateCharacter(ctx context.Context, newCharacter model.Character) error
	DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error
}

type CharacterRepository struct {
	characterCollection *mongo.Collection
}

func NewCharacterRepository(client *mongo.Client) *CharacterRepository {
	return &CharacterRepository{
		characterCollection: client.Database("charDB").Collection("characters"),
	}
}

// EnsureIndexes builds the index used by the caller's character list.
func (cr *CharacterRepository) EnsureIndexes(ctx context.Context) error {
	_, err := cr.characterCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "ownerid", Value: 1}, {Key: "_id", Value: 1}},
	})
	if err != nil {
		return fmt.Errorf("create character indexes: %w", err)
	}
	return nil
}

// BackfillMissingAges sets age to 0 on characters saved before age was required.
// Those documents omitted the field because 0 was treated as empty.
// Characters that already have an age are left unchanged. Running it again changes nothing.
func (cr *CharacterRepository) BackfillMissingAges(ctx context.Context) error {
	result, err := cr.characterCollection.UpdateMany(ctx, bson.D{
		{Key: "age", Value: nil},
	}, bson.D{
		{Key: "$set", Value: bson.D{{Key: "age", Value: 0}}},
	})
	if err != nil {
		return fmt.Errorf("backfill character ages: %w", err)
	}
	if result.ModifiedCount > 0 {
		slog.Info("backfilled missing character ages", "updated", result.ModifiedCount)
	}
	return nil
}

func (cr *CharacterRepository) FindAllByUser(ctx context.Context, ownerID string, after bson.ObjectID, count int64) ([]*model.Character, error) {
	filter := bson.D{{Key: "ownerid", Value: ownerID}}
	if !after.IsZero() {
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$gt", Value: after}}})
	}
	cursor, err := cr.characterCollection.Find(
		ctx,
		filter,
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(count),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	characters := make([]*model.Character, 0)
	for cursor.Next(ctx) {
		var character model.Character
		if err := cursor.Decode(&character); err != nil {
			return nil, err
		}
		characters = append(characters, &character)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return characters, nil
}

func (cr *CharacterRepository) FindByCharacterID(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	character := &model.Character{}
	err := cr.characterCollection.FindOne(ctx, bson.D{
		{Key: "_id", Value: characterID},
		{Key: "ownerid", Value: ownerID},
	}).Decode(character)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return character, nil
}

func (cr *CharacterRepository) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	newCharacter.ID = bson.NewObjectID()
	if _, err := cr.characterCollection.InsertOne(ctx, newCharacter); err != nil {
		return nil, err
	}
	return &newCharacter, nil
}

func (cr *CharacterRepository) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	result, err := cr.characterCollection.UpdateOne(
		ctx,
		bson.D{
			{Key: "_id", Value: newCharacter.ID},
			{Key: "ownerid", Value: newCharacter.OwnerID},
		},
		bson.M{"$set": bson.M{
			"name": newCharacter.Name,
			"age":  newCharacter.Age,
		}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func (cr *CharacterRepository) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	result, err := cr.characterCollection.DeleteOne(ctx, bson.D{
		{Key: "ownerid", Value: ownerID},
		{Key: "_id", Value: characterID},
	})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
