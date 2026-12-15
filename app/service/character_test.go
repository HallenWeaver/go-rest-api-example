package service

import (
	"context"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/helper"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type MockCharacterRepository struct{}

type MockCharacterRepositoryWithErrors struct{}

func (mcr *MockCharacterRepository) FindAllByUser(ctx context.Context, ownerID string, after bson.ObjectID, count int64) ([]*model.Character, error) {
	return []*model.Character{}, nil
}
func (mcr *MockCharacterRepository) FindByCharacterID(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return &model.Character{}, nil
}
func (mcr *MockCharacterRepository) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	return &newCharacter, nil
}
func (mcr *MockCharacterRepository) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	return nil
}
func (mcr *MockCharacterRepository) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return nil
}

func (mcrwe *MockCharacterRepositoryWithErrors) FindAllByUser(ctx context.Context, ownerID string, after bson.ObjectID, count int64) ([]*model.Character, error) {
	return nil, helper.ErrorMessageTesting
}
func (mcrwe *MockCharacterRepositoryWithErrors) FindByCharacterID(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return nil, helper.ErrorMessageTesting
}
func (mcrwe *MockCharacterRepositoryWithErrors) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	return nil, helper.ErrorMessageTesting
}
func (mcrwe *MockCharacterRepositoryWithErrors) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	return helper.ErrorMessageTesting
}
func (mcrwe *MockCharacterRepositoryWithErrors) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return helper.ErrorMessageTesting
}

type MockCharacterRepositoryWrapper struct {
	characterRepo  repository.ICharacterRepository
	isValidTesting bool
}

type fixedCharacterRepository struct {
	characters []*model.Character
}

func (f *fixedCharacterRepository) FindAllByUser(ctx context.Context, ownerID string, after bson.ObjectID, count int64) ([]*model.Character, error) {
	return f.characters, nil
}
func (f *fixedCharacterRepository) FindByCharacterID(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return nil, nil
}
func (f *fixedCharacterRepository) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	return nil, nil
}
func (f *fixedCharacterRepository) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	return nil
}
func (f *fixedCharacterRepository) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return nil
}

func TestCharacterPageOmitsNextWhenTheFinalPageIsExact(t *testing.T) {
	only := bson.NewObjectID()
	svc := NewCharacterService(&fixedCharacterRepository{
		characters: []*model.Character{{ID: only, Name: "Ada"}},
	})

	page, err := svc.GetCharacters(context.Background(), "owner", bson.ObjectID{}, 1)
	assert.NoError(t, err)
	assert.Len(t, page.Characters, 1)
	assert.Empty(t, page.Next)
}

func TestCharacterPageSetsNextOnlyWhenAnotherPageExists(t *testing.T) {
	first := bson.NewObjectID()
	second := bson.NewObjectID()
	svc := NewCharacterService(&fixedCharacterRepository{
		characters: []*model.Character{{ID: first, Name: "Ada"}, {ID: second, Name: "Bea"}},
	})

	page, err := svc.GetCharacters(context.Background(), "owner", bson.ObjectID{}, 1)
	assert.NoError(t, err)
	assert.Len(t, page.Characters, 1)
	assert.Equal(t, first, page.Characters[0].ID)
	assert.Equal(t, first.Hex(), page.Next)
}

func TestCharacterServiceRejectsMissingAge(t *testing.T) {
	svc := NewCharacterService(&MockCharacterRepository{})
	character := model.Character{Name: "Ada"}

	_, err := svc.CreateCharacter(context.Background(), character)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)

	err = svc.UpdateCharacter(context.Background(), character)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)

	negative := -1
	_, err = svc.CreateCharacter(context.Background(), model.Character{Name: "Ada", Age: &negative})
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
}

func TestCharacterService(t *testing.T) {
	characterRepos := []MockCharacterRepositoryWrapper{
		{characterRepo: &MockCharacterRepository{}, isValidTesting: true},
		{characterRepo: &MockCharacterRepositoryWithErrors{}, isValidTesting: false},
	}

	for _, characterRepo := range characterRepos {
		characterService := NewCharacterService(characterRepo.characterRepo)
		age := 20
		character := model.Character{Name: "Ada", Age: &age}

		page, err := characterService.GetCharacters(context.Background(), "", bson.ObjectID{}, 10)
		if characterRepo.isValidTesting {
			assert.NoError(t, err)
			assert.NotNil(t, page.Characters)
		} else {
			assert.Error(t, err)
		}

		returnedCharacter, err := characterService.GetCharacter(context.Background(), "", bson.NewObjectID())
		helper.AssertValidityCondition(t, returnedCharacter, err, characterRepo.isValidTesting)

		createdCharacter, err := characterService.CreateCharacter(context.Background(), character)
		helper.AssertValidityCondition(t, createdCharacter, err, characterRepo.isValidTesting)

		err = characterService.UpdateCharacter(context.Background(), character)
		if characterRepo.isValidTesting {
			assert.NoError(t, err)
		} else {
			assert.Error(t, err)
		}

		err = characterService.DeleteCharacter(context.Background(), "", bson.NewObjectID())
		if characterRepo.isValidTesting {
			assert.NoError(t, err)
		} else {
			assert.Error(t, err)
		}
	}
}
