package service

import (
	"context"
	"strings"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/helper"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type recordingUserRepository struct {
	saved      *model.User
	byUsername *model.User
	byID       *model.User
	insertErr  error
	findErr    error
	creates    int
}

func (r *recordingUserRepository) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	r.creates++
	if r.insertErr != nil {
		return nil, r.insertErr
	}
	stored := newUser
	r.saved = &stored
	return &stored, nil
}

func (r *recordingUserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.byUsername == nil {
		return nil, apperr.ErrNotFound
	}
	return r.byUsername, nil
}

func (r *recordingUserRepository) FindByID(ctx context.Context, userID string) (*model.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.byID == nil {
		return nil, apperr.ErrNotFound
	}
	return r.byID, nil
}

func validUser() model.User {
	return model.User{
		Email:    "ada@example.com",
		Username: "ada",
		Password: "password1",
	}
}

func TestCreateUserRejectsLongPasswordBeforeSave(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)
	user := validUser()
	user.Password = strings.Repeat("a", 73)

	_, err := svc.CreateUser(context.Background(), user, model.Standard)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Zero(t, repo.creates)
}

func TestCreateUserRejectsMultibytePasswordBelowEightCharacters(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)
	user := validUser()
	user.Password = "éééé"

	_, err := svc.CreateUser(context.Background(), user, model.Standard)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Zero(t, repo.creates)
}

func TestCreateUserRejectsShortPasswordBeforeSave(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)
	user := validUser()
	user.Password = "short"

	_, err := svc.CreateUser(context.Background(), user, model.Standard)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Zero(t, repo.creates)
}

func TestCreateUserRejectsBadEmailBeforeSave(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)
	user := validUser()
	user.Email = "not-an-email"

	_, err := svc.CreateUser(context.Background(), user, model.Standard)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Zero(t, repo.creates)
}

func TestCreateUserRejectsOversizedIdentityFields(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	longName := validUser()
	longName.Username = strings.Repeat("a", maxUsernameLength+1)
	_, err := svc.CreateUser(context.Background(), longName, model.Standard)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Zero(t, repo.creates)

	longEmail := validUser()
	longEmail.Email = strings.Repeat("a", maxEmailLength) + "@example.com"
	_, err = svc.CreateUser(context.Background(), longEmail, model.Standard)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Zero(t, repo.creates)
}

func TestCreateUserStoresHashAndClearsReturnedPassword(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)
	user := validUser()
	user.Role = model.Admin
	user.IsActive = false

	created, err := svc.CreateUser(context.Background(), user, model.Standard)
	require.NoError(t, err)
	require.NotNil(t, repo.saved)
	assert.Equal(t, model.Standard, repo.saved.Role)
	assert.True(t, repo.saved.IsActive)
	assert.Empty(t, created.Password)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(repo.saved.Password), []byte("password1")))
}

func TestLoginUserRejectsInactiveAccount(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	require.NoError(t, err)
	repo := &recordingUserRepository{byUsername: &model.User{
		Username: "ada",
		Password: string(hash),
		IsActive: false,
	}}
	svc := NewUserService(repo)

	_, err = svc.LoginUser(context.Background(), model.TokenRequest{Username: "ada", Password: "password1"})
	assert.ErrorIs(t, err, apperr.ErrInvalidCredentials)
}

func TestLoginUserClearsPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	require.NoError(t, err)
	repo := &recordingUserRepository{byUsername: &model.User{
		Username: "ada",
		Password: string(hash),
		IsActive: true,
	}}
	svc := NewUserService(repo)

	user, err := svc.LoginUser(context.Background(), model.TokenRequest{Username: "ada", Password: "password1"})
	require.NoError(t, err)
	assert.Empty(t, user.Password)
}

func TestLoginUserRejectsWrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	require.NoError(t, err)
	repo := &recordingUserRepository{byUsername: &model.User{
		Password: string(hash),
		IsActive: true,
	}}
	svc := NewUserService(repo)

	_, err = svc.LoginUser(context.Background(), model.TokenRequest{Username: "ada", Password: "not-the-password"})
	assert.ErrorIs(t, err, apperr.ErrInvalidCredentials)
}

func TestLoginUserRejectsUnknownUsername(t *testing.T) {
	calls := 0
	original := compareHash
	compareHash = func(hashedPassword, password []byte) error {
		calls++
		return original(hashedPassword, password)
	}
	t.Cleanup(func() { compareHash = original })

	svc := NewUserService(&recordingUserRepository{})
	_, err := svc.LoginUser(context.Background(), model.TokenRequest{Username: "missing", Password: "password1"})
	assert.ErrorIs(t, err, apperr.ErrInvalidCredentials)
	assert.Equal(t, 1, calls)
}

func TestLoginUserReturnsRepositoryFailure(t *testing.T) {
	svc := NewUserService(&recordingUserRepository{findErr: helper.ErrorMessageTesting})
	_, err := svc.LoginUser(context.Background(), model.TokenRequest{Username: "ada", Password: "password1"})
	assert.ErrorIs(t, err, helper.ErrorMessageTesting)
}

func TestConfirmActive(t *testing.T) {
	repo := &recordingUserRepository{byID: &model.User{IsActive: true}}
	svc := NewUserService(repo)
	assert.NoError(t, svc.ConfirmActive(context.Background(), "user-1"))

	repo.byID.IsActive = false
	assert.ErrorIs(t, svc.ConfirmActive(context.Background(), "user-1"), apperr.ErrInvalidCredentials)

	repo.byID = nil
	assert.ErrorIs(t, svc.ConfirmActive(context.Background(), "missing"), apperr.ErrInvalidCredentials)

	repo.findErr = helper.ErrorMessageTesting
	assert.ErrorIs(t, svc.ConfirmActive(context.Background(), "user-1"), helper.ErrorMessageTesting)
}
