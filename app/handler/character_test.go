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

type MockCharacterService struct {
	page model.CharacterPage
}

type MockCharacterServiceWithErrors struct{}

func (mcs *MockCharacterService) GetCharacters(ctx context.Context, ownerID string, after bson.ObjectID, limit int64) (model.CharacterPage, error) {
	if mcs.page.Characters == nil {
		mcs.page.Characters = []*model.Character{}
	}
	return mcs.page, nil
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

func (mcswe *MockCharacterServiceWithErrors) GetCharacters(ctx context.Context, ownerID string, after bson.ObjectID, limit int64) (model.CharacterPage, error) {
	return model.CharacterPage{}, helper.ErrorMessageTesting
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

type ownerSpy struct {
	MockCharacterService
	ownerID string
	after   bson.ObjectID
}

func (s *ownerSpy) GetCharacters(ctx context.Context, ownerID string, after bson.ObjectID, limit int64) (model.CharacterPage, error) {
	s.ownerID = ownerID
	s.after = after
	return model.CharacterPage{Characters: []*model.Character{}}, nil
}

func (s *ownerSpy) GetCharacter(ctx context.Context, ownerID string, characterID bson.ObjectID) (*model.Character, error) {
	s.ownerID = ownerID
	return &model.Character{Name: "Ada"}, nil
}

func TestGetCharactersReturnsAPage(t *testing.T) {
	next := bson.NewObjectID()
	h := NewCharacterHandler(&MockCharacterService{page: model.CharacterPage{
		Characters: []*model.Character{{Name: "Ada"}},
		Next:       next.Hex(),
	}})
	router := gin.New()
	router.GET("/character", auth.RequireUser(testTokens, &MockUserService{}), h.GetCharacters)
	recorder := perform(t, router, http.MethodGet, "/character", nil, true)
	assert.Equal(t, http.StatusOK, recorder.Code)

	var body model.CharacterPage
	assert.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, next.Hex(), body.Next)
	assert.Len(t, body.Characters, 1)
	assert.Equal(t, "Ada", body.Characters[0].Name)
}

func TestGetCharactersUsesTheCallerAndCursor(t *testing.T) {
	userID := bson.NewObjectID().Hex()
	token, err := testTokens.Generate(userID)
	assert.NoError(t, err)
	after := bson.NewObjectID()
	spy := &ownerSpy{}
	router := gin.New()
	router.GET("/character", auth.RequireUser(testTokens, &MockUserService{}), NewCharacterHandler(spy).GetCharacters)
	router.GET("/character/:id", auth.RequireUser(testTokens, &MockUserService{}), NewCharacterHandler(spy).GetCharacter)

	req := httptest.NewRequest(http.MethodGet, "/character?after="+after.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, userID, spy.ownerID)
	assert.Equal(t, after, spy.after)

	target := "/character/" + bson.NewObjectID().Hex()
	req = httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, userID, spy.ownerID)
}

func TestGetCharactersRejectsBadPaging(t *testing.T) {
	h := NewCharacterHandler(&MockCharacterService{})
	router := gin.New()
	router.GET("/character", auth.RequireUser(testTokens, &MockUserService{}), h.GetCharacters)
	for _, target := range []string{"/character?limit=0", "/character?limit=101", "/character?after=nope"} {
		assert.Equal(t, http.StatusBadRequest, perform(t, router, http.MethodGet, target, nil, true).Code, target)
	}
}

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
