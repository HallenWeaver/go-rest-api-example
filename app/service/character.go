package service

import (
	"context"
	"fmt"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ICharacterService interface {
	GetCharacters(ctx context.Context, ownerID string, after bson.ObjectID, limit int64) (model.CharacterPage, error)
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

func (cs *CharacterService) GetCharacters(ctx context.Context, ownerID string, after bson.ObjectID, limit int64) (model.CharacterPage, error) {
	// One extra record tells us whether another page exists without advertising
	// a cursor when this page is exactly full.
	characters, err := cs.CharacterRepository.FindAllByUser(ctx, ownerID, after, limit+1)
	if err != nil {
		return model.CharacterPage{}, err
	}
	if characters == nil {
		characters = []*model.Character{}
	}
	page := model.CharacterPage{Characters: characters}
	if limit > 0 && int64(len(characters)) > limit {
		page.Characters = characters[:limit]
		page.Next = page.Characters[len(page.Characters)-1].ID.Hex()
	}
	return page, nil
}

func (cs *CharacterService) GetCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return cs.CharacterRepository.FindByCharacterID(ctx, ownerID, characterID)
}

func (cs *CharacterService) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	if err := validateCharacter(newCharacter); err != nil {
		return nil, err
	}
	return cs.CharacterRepository.CreateCharacter(ctx, newCharacter)
}

func (cs *CharacterService) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	if err := validateCharacter(newCharacter); err != nil {
		return err
	}
	return cs.CharacterRepository.UpdateCharacter(ctx, newCharacter)
}

func validateCharacter(character model.Character) error {
	if character.Age == nil {
		return fmt.Errorf("%w: age is required", apperr.ErrInvalidInput)
	}
	if *character.Age < 0 {
		return fmt.Errorf("%w: age must be zero or greater", apperr.ErrInvalidInput)
	}
	return nil
}

func (cs *CharacterService) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return cs.CharacterRepository.DeleteCharacter(ctx, ownerID, characterID)
}
