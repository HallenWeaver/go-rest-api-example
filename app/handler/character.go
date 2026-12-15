package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	defaultCharacterLimit = 10
	maxCharacterLimit     = 100
)

type CharacterHandler struct {
	CharacterService service.ICharacterService
}

func NewCharacterHandler(characterService service.ICharacterService) *CharacterHandler {
	return &CharacterHandler{CharacterService: characterService}
}

func (h *CharacterHandler) GetCharacters(c *gin.Context) {
	ownerID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}

	limit, err := parseLimit(c)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	after, err := parseAfter(c)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	page, err := h.CharacterService.GetCharacters(c.Request.Context(), ownerID, after, limit)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *CharacterHandler) GetCharacter(c *gin.Context) {
	ownerID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}

	characterID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid character id"})
		return
	}

	character, err := h.CharacterService.GetCharacter(c.Request.Context(), ownerID, characterID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, character)
}

func (h *CharacterHandler) CreateCharacter(c *gin.Context) {
	ownerID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}

	var newCharacter model.Character
	if !bindJSON(c, &newCharacter, "") {
		return
	}
	newCharacter.OwnerID = ownerID

	savedCharacter, err := h.CharacterService.CreateCharacter(c.Request.Context(), newCharacter)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, savedCharacter)
}

func (h *CharacterHandler) UpdateCharacter(c *gin.Context) {
	ownerID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}

	var editCharacter model.Character
	if !bindJSON(c, &editCharacter, "") {
		return
	}

	characterID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid character id"})
		return
	}
	editCharacter.ID = characterID
	editCharacter.OwnerID = ownerID

	if err := h.CharacterService.UpdateCharacter(c.Request.Context(), editCharacter); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, editCharacter)
}

func (h *CharacterHandler) DeleteCharacter(c *gin.Context) {
	ownerID, ok := auth.CurrentUserID(c)
	if !ok {
		writeUnauthorized(c)
		return
	}

	characterID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid character id"})
		return
	}

	if err := h.CharacterService.DeleteCharacter(c.Request.Context(), ownerID, characterID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseLimit(c *gin.Context) (int64, error) {
	raw := c.Query("limit")
	if raw == "" {
		return defaultCharacterLimit, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 || n > maxCharacterLimit {
		return 0, fmt.Errorf("%w: limit must be an integer from 1 to %d", apperr.ErrInvalidInput, maxCharacterLimit)
	}
	return n, nil
}

func parseAfter(c *gin.Context) (bson.ObjectID, error) {
	raw := c.Query("after")
	if raw == "" {
		return bson.ObjectID{}, nil
	}
	id, err := bson.ObjectIDFromHex(raw)
	if err != nil {
		return bson.ObjectID{}, fmt.Errorf("%w: after must be a character id", apperr.ErrInvalidInput)
	}
	return id, nil
}
