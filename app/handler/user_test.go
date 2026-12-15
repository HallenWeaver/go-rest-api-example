package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/middleware"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestUserHandler(t *testing.T) {
	testUserOK := model.User{
		Email:    "bastian@weavermail.com",
		Username: "Andraus23",
		Password: "Subvers10N",
	}

	testCases := map[string]MockUserTestCaseWrapper{
		"Normal Path Test": {
			userService:        &MockUserService{},
			userPayload:        &testUserOK,
			ExpectedStatusCode: http.StatusCreated,
		},
		"Invalid Login Payload Test": {
			userService:        &MockUserService{},
			userPayload:        "{",
			ExpectedStatusCode: http.StatusBadRequest,
		},
		"User Service Error Test": {
			userService:        &MockUserServiceWithErrors{},
			userPayload:        &testUserOK,
			ExpectedStatusCode: http.StatusInternalServerError,
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			userHandler := NewUserHandler(testCase.userService)
			router := gin.New()
			router.POST("/user", userHandler.CreateStandardUser)

			jsonValue, err := json.Marshal(testCase.userPayload)
			assert.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/user", bytes.NewBuffer(jsonValue))
			req.Header.Set("Content-Type", "application/json")
			httpRecorder := httptest.NewRecorder()
			router.ServeHTTP(httpRecorder, req)

			assert.Equal(t, testCase.ExpectedStatusCode, httpRecorder.Code)
		})
	}
}

type conflictUserService struct {
	MockUserService
}

func (s *conflictUserService) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	return nil, apperr.ErrConflict
}

func TestCreateUserReportsDuplicateAsConflict(t *testing.T) {
	router := gin.New()
	router.POST("/user", NewUserHandler(&conflictUserService{}).CreateStandardUser)
	status := serveUser(t, router, &model.User{Email: "ada@example.com", Username: "ada", Password: "password1"})
	assert.Equal(t, http.StatusConflict, status)
}

func TestCreateUserRejectsAnOversizedBody(t *testing.T) {
	router := gin.New()
	router.Use(middleware.LimitBody(32))
	router.POST("/user", NewUserHandler(&MockUserService{}).CreateStandardUser)
	body := `{"email":"` + strings.Repeat("a", 80) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}

func serveUser(t *testing.T, router *gin.Engine, body any) int {
	t.Helper()
	payload, err := json.Marshal(body)
	assert.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/user", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder.Code
}
