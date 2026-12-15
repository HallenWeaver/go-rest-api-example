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

func TestAuthenticationHandler(t *testing.T) {
	testUserOK := model.TokenRequest{
		Username: "Andraus23",
		Password: "Subvers10N",
	}

	testCases := map[string]MockUserTestCaseWrapper{
		"Normal Path Test": {
			userService:        &MockUserService{},
			userPayload:        &testUserOK,
			ExpectedStatusCode: http.StatusOK,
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
			authenticationHandler := NewAuthenticationHandler(testCase.userService, testTokens)
			router := gin.New()
			router.POST("/authenticate", authenticationHandler.LoginUser)

			jsonValue, err := json.Marshal(testCase.userPayload)
			assert.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/authenticate", bytes.NewBuffer(jsonValue))
			req.Header.Set("Content-Type", "application/json")
			httpRecorder := httptest.NewRecorder()
			router.ServeHTTP(httpRecorder, req)

			assert.Equal(t, testCase.ExpectedStatusCode, httpRecorder.Code)
		})
	}
}
