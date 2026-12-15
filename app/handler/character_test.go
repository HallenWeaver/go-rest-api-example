package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/helper"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type MockCharacterService struct{}

type MockCharacterServiceWithErrors struct{}

func (mcs *MockCharacterService) GetCharacters(ctx context.Context, ownerID string, limit int64) ([]*model.Character, error) {
	return []*model.Character{}, nil
}
func (mcs *MockCharacterService) GetCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return &model.Character{}, nil
}
func (mcs *MockCharacterService) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	return &model.Character{}, nil
}
func (mcs *MockCharacterService) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	return nil
}
func (mcs *MockCharacterService) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return nil
}

func (mcswe *MockCharacterServiceWithErrors) GetCharacters(ctx context.Context, ownerID string, limit int64) ([]*model.Character, error) {
	return []*model.Character{}, helper.ErrorMessageTesting
}
func (mcswe *MockCharacterServiceWithErrors) GetCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	return nil, helper.ErrorMessageTesting
}
func (mcswe *MockCharacterServiceWithErrors) CreateCharacter(ctx context.Context, newCharacter model.Character) (*model.Character, error) {
	return nil, helper.ErrorMessageTesting
}
func (mcswe *MockCharacterServiceWithErrors) UpdateCharacter(ctx context.Context, newCharacter model.Character) error {
	return helper.ErrorMessageTesting
}
func (mcswe *MockCharacterServiceWithErrors) DeleteCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) error {
	return helper.ErrorMessageTesting
}

type characterCase struct {
	service        service.ICharacterService
	authenticated  bool
	expectedStatus int
	id             string
	body           any
}

func TestCharacterHandlerGetCharacters(t *testing.T) {
	cases := map[string]characterCase{
		"Normal Path Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusOK,
		},
		"Unauthorized User Test": {
			service:        &MockCharacterService{},
			authenticated:  false,
			expectedStatus: http.StatusUnauthorized,
		},
		"Character Service Error Test": {
			service:        &MockCharacterServiceWithErrors{},
			authenticated:  true,
			expectedStatus: http.StatusInternalServerError,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := NewCharacterHandler(tc.service)
			router := gin.New()
			router.GET("/character", auth.RequireUser(testTokens, &MockUserService{}), h.GetCharacters)
			assert.Equal(t, tc.expectedStatus, perform(t, router, http.MethodGet, "/character", nil, tc.authenticated).Code)
		})
	}
}

func TestCharacterHandlerGetCharacter(t *testing.T) {
	validID := bson.NewObjectID().Hex()
	cases := map[string]characterCase{
		"Normal Path Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusOK,
			id:             validID,
		},
		"Unauthorized User Test": {
			service:        &MockCharacterService{},
			authenticated:  false,
			expectedStatus: http.StatusUnauthorized,
			id:             validID,
		},
		"Invalid Character ID Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusBadRequest,
			id:             "abc",
		},
		"Character Service Error Test": {
			service:        &MockCharacterServiceWithErrors{},
			authenticated:  true,
			expectedStatus: http.StatusInternalServerError,
			id:             validID,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := NewCharacterHandler(tc.service)
			router := gin.New()
			router.GET("/character/:id", auth.RequireUser(testTokens, &MockUserService{}), h.GetCharacter)
			assert.Equal(t, tc.expectedStatus, perform(t, router, http.MethodGet, "/character/"+tc.id, nil, tc.authenticated).Code)
		})
	}
}

func TestCharacterHandlerCreateCharacter(t *testing.T) {
	valid := model.Character{Name: "Hallen Weaver", Age: intPtr(20)}
	cases := map[string]characterCase{
		"Normal Path Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusCreated,
			body:           valid,
		},
		"Unauthorized User Test": {
			service:        &MockCharacterService{},
			authenticated:  false,
			expectedStatus: http.StatusUnauthorized,
			body:           valid,
		},
		"Invalid Payload Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusBadRequest,
			body:           "{",
		},
		"Character Service Error Test": {
			service:        &MockCharacterServiceWithErrors{},
			authenticated:  true,
			expectedStatus: http.StatusInternalServerError,
			body:           valid,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := NewCharacterHandler(tc.service)
			router := gin.New()
			router.POST("/character", auth.RequireUser(testTokens, &MockUserService{}), h.CreateCharacter)
			assert.Equal(t, tc.expectedStatus, perform(t, router, http.MethodPost, "/character", tc.body, tc.authenticated).Code)
		})
	}
}

func TestCharacterHandlerUpdateCharacter(t *testing.T) {
	validID := bson.NewObjectID().Hex()
	valid := model.Character{Name: "Hallen Weaver", Age: intPtr(21)}
	cases := map[string]characterCase{
		"Normal Path Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusOK,
			id:             validID,
			body:           valid,
		},
		"Unauthorized User Test": {
			service:        &MockCharacterService{},
			authenticated:  false,
			expectedStatus: http.StatusUnauthorized,
			id:             validID,
			body:           valid,
		},
		"Invalid ID Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusBadRequest,
			id:             "abc",
			body:           valid,
		},
		"Invalid Payload Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusBadRequest,
			id:             validID,
			body:           "{",
		},
		"Character Service Error Test": {
			service:        &MockCharacterServiceWithErrors{},
			authenticated:  true,
			expectedStatus: http.StatusInternalServerError,
			id:             validID,
			body:           valid,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := NewCharacterHandler(tc.service)
			router := gin.New()
			router.PUT("/character/:id", auth.RequireUser(testTokens, &MockUserService{}), h.UpdateCharacter)
			target := fmt.Sprintf("/character/%s", tc.id)
			assert.Equal(t, tc.expectedStatus, perform(t, router, http.MethodPut, target, tc.body, tc.authenticated).Code)
		})
	}
}

func intPtr(n int) *int { return &n }

func TestCreateCharacterAcceptsZeroAge(t *testing.T) {
	h := NewCharacterHandler(&MockCharacterService{})
	router := gin.New()
	router.POST("/character", auth.RequireUser(testTokens, &MockUserService{}), h.CreateCharacter)
	status := perform(t, router, http.MethodPost, "/character", map[string]any{"name": "Ada", "age": 0}, true).Code
	assert.Equal(t, http.StatusCreated, status)
}

func TestCreateCharacterRejectsMissingAge(t *testing.T) {
	h := NewCharacterHandler(&MockCharacterService{})
	router := gin.New()
	router.POST("/character", auth.RequireUser(testTokens, &MockUserService{}), h.CreateCharacter)
	status := perform(t, router, http.MethodPost, "/character", map[string]any{"name": "Ada"}, true).Code
	assert.Equal(t, http.StatusBadRequest, status)
}

func TestUpdateCharacterRejectsMissingAge(t *testing.T) {
	h := NewCharacterHandler(&MockCharacterService{})
	router := gin.New()
	id := bson.NewObjectID().Hex()
	router.PUT("/character/:id", auth.RequireUser(testTokens, &MockUserService{}), h.UpdateCharacter)
	status := perform(t, router, http.MethodPut, "/character/"+id, map[string]any{"name": "Ada"}, true).Code
	assert.Equal(t, http.StatusBadRequest, status)
}

func TestCharacterHandlerDeleteCharacter(t *testing.T) {
	validID := bson.NewObjectID().Hex()
	cases := map[string]characterCase{
		"Normal Path Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusNoContent,
			id:             validID,
		},
		"Unauthorized User Test": {
			service:        &MockCharacterService{},
			authenticated:  false,
			expectedStatus: http.StatusUnauthorized,
			id:             validID,
		},
		"Invalid ID Test": {
			service:        &MockCharacterService{},
			authenticated:  true,
			expectedStatus: http.StatusBadRequest,
			id:             "abc",
		},
		"Character Service Error Test": {
			service:        &MockCharacterServiceWithErrors{},
			authenticated:  true,
			expectedStatus: http.StatusInternalServerError,
			id:             validID,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := NewCharacterHandler(tc.service)
			router := gin.New()
			router.DELETE("/character/:id", auth.RequireUser(testTokens, &MockUserService{}), h.DeleteCharacter)
			target := fmt.Sprintf("/character/%s", tc.id)
			assert.Equal(t, tc.expectedStatus, perform(t, router, http.MethodDelete, target, nil, tc.authenticated).Code)
		})
	}
}

func perform(t *testing.T, router *gin.Engine, method, target string, body any, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		assert.NoError(t, err)
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", "application/json")
	if authenticated {
		token, err := testTokens.Generate(bson.NewObjectID().Hex())
		assert.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+token)
	} else {
		req.Header.Set("Authorization", "invalid token")
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}
