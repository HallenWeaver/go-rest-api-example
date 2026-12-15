package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestBackfillMissingAges(t *testing.T) {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		t.Skip("MONGODB_URI is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		disconnectCtx, cancelDisconnect := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelDisconnect()
		_ = client.Disconnect(disconnectCtx)
	})
	if err := client.Ping(ctx, nil); err != nil {
		t.Skip("mongodb is not reachable")
	}

	collection := client.Database("charDB_migration_test").Collection("characters")
	t.Cleanup(func() {
		dropCtx, cancelDrop := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelDrop()
		_ = collection.Drop(dropCtx)
	})

	if _, err := collection.InsertMany(ctx, []any{
		bson.D{{Key: "name", Value: "Legacy"}, {Key: "ownerid", Value: "user-1"}},
		bson.D{{Key: "name", Value: "Current"}, {Key: "ownerid", Value: "user-1"}, {Key: "age", Value: 41}},
	}); err != nil {
		t.Fatal(err)
	}

	repo := &CharacterRepository{characterCollection: collection}
	if err := repo.BackfillMissingAges(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repo.BackfillMissingAges(ctx); err != nil {
		t.Fatal(err)
	}

	var legacy model.Character
	if err := collection.FindOne(ctx, bson.D{{Key: "name", Value: "Legacy"}}).Decode(&legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.Age == nil || *legacy.Age != 0 {
		t.Fatalf("legacy age = %v, want 0", legacy.Age)
	}

	var current model.Character
	if err := collection.FindOne(ctx, bson.D{{Key: "name", Value: "Current"}}).Decode(&current); err != nil {
		t.Fatal(err)
	}
	if current.Age == nil || *current.Age != 41 {
		t.Fatalf("current age = %v, want 41", current.Age)
	}
}
