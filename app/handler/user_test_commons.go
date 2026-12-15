package handler

import (
	"context"
	"os"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/auth"
	"github.com/HallenWeaver/go-rest-api-example/app/helper"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/service"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

var testTokens = newTestTokens()

func newTestTokens() *auth.Service {
	svc, err := auth.NewService("test-secret-please-change")
	if err != nil {
		panic(err)
	}
	return svc
}

type MockUserService struct{}

type MockUserServiceWithErrors struct{}

func (mus *MockUserService) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	return &newUser, nil
}

func (mus *MockUserService) LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error) {
	return &model.User{Username: loginUser.Username}, nil
}

func (mus *MockUserService) ConfirmActive(ctx context.Context, userID string) (model.UserRole, error) {
	return model.Standard, nil
}

func (mus *MockUserService) EnsureAdmin(ctx context.Context, username, password, email string) error {
	return nil
}

func (mus *MockUserService) ListAccounts(ctx context.Context) ([]model.Account, error) {
	return []model.Account{}, nil
}

func (mus *MockUserService) SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error) {
	return model.Account{}, nil
}

func (muswe *MockUserServiceWithErrors) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	return nil, helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error) {
	return nil, helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) ConfirmActive(ctx context.Context, userID string) (model.UserRole, error) {
	return "", helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) EnsureAdmin(ctx context.Context, username, password, email string) error {
	return helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) ListAccounts(ctx context.Context) ([]model.Account, error) {
	return nil, helper.ErrorMessageTesting
}

func (muswe *MockUserServiceWithErrors) SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error) {
	return model.Account{}, helper.ErrorMessageTesting
}

type MockUserTestCaseWrapper struct {
	userService        service.IUserService
	userPayload        any
	ExpectedStatusCode int
}
