package service

import (
	"context"

	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ICharacterService interface {
	GetCharacters(ctx context.Context, ownerID string, limit int64) ([]*model.Character, error)
	GetCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error)
	CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error)
	UpdateCharacter(ctx context.Context, newCharacter model.Character) error
	DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error
}

type CharacterService struct {
	CharacterRepository repository.ICharacterRepository
}

func NewCharacterService(characterRepository repository.ICharacterRepository) *CharacterService {
	return &CharacterService{CharacterRepository: characterRepository}
}

func (cs *CharacterService) GetCharacters(ctx context.Context, ownerID string, limit int64) ([]*model.Character, error) {
	return cs.CharacterRepository.FindAllByUser(ctx, ownerID, limit)
}

func (cs *CharacterService) GetCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return cs.CharacterRepository.FindByCharacterID(ctx, ownerID, characterID)
}

func (cs *CharacterService) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	return cs.CharacterRepository.CreateCharacter(ctx, newCharacter)
}

func (cs *CharacterService) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	return cs.CharacterRepository.UpdateCharacter(ctx, newCharacter)
}

func (cs *CharacterService) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return cs.CharacterRepository.DeleteCharacter(ctx, ownerID, characterID)
}
