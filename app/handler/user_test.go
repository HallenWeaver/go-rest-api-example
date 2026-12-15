package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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
