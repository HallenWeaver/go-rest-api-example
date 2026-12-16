package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/helper"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

type recordingUserRepository struct {
	saved       *model.User
	byUsername  *model.User
	byID        *model.User
	users       []*model.User
	insertErr   error
	findErr     error
	updateErr   error
	creates     int
	roleWrites   int
	roleWriteID  string
	activeWrite  string
	activeValue bool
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

func (r *recordingUserRepository) ListUsers(ctx context.Context) ([]*model.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.users == nil {
		return []*model.User{}, nil
	}
	return r.users, nil
}

func (r *recordingUserRepository) SetActive(ctx context.Context, userID string, active bool) (*model.User, error) {
	r.activeWrite = userID
	r.activeValue = active
	if r.updateErr != nil {
		return nil, r.updateErr
	}
	if r.byID == nil {
		return nil, apperr.ErrNotFound
	}
	updated := *r.byID
	updated.IsActive = active
	return &updated, nil
}

func (r *recordingUserRepository) SetRole(ctx context.Context, userID string, role model.UserRole) error {
	r.roleWrites++
	r.roleWriteID = userID
	if r.updateErr != nil {
		return r.updateErr
	}
	if r.byUsername == nil {
		return apperr.ErrNotFound
	}
	r.byUsername.Role = role
	return nil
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
	repo := &recordingUserRepository{byID: &model.User{IsActive: true, Role: model.Standard}}
	svc := NewUserService(repo)
	role, err := svc.ConfirmActive(context.Background(), "user-1")
	assert.NoError(t, err)
	assert.Equal(t, model.Standard, role)

	repo.byID.IsActive = false
	_, err = svc.ConfirmActive(context.Background(), "user-1")
	assert.ErrorIs(t, err, apperr.ErrInvalidCredentials)

	repo.byID = nil
	_, err = svc.ConfirmActive(context.Background(), "missing")
	assert.ErrorIs(t, err, apperr.ErrInvalidCredentials)

	repo.findErr = helper.ErrorMessageTesting
	_, err = svc.ConfirmActive(context.Background(), "user-1")
	assert.ErrorIs(t, err, helper.ErrorMessageTesting)
}

func TestEnsureAdminCreatesMissingUser(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "local-admin", "local-admin-password", "local-admin@localhost")
	require.NoError(t, err)
	require.NotNil(t, repo.saved)
	assert.Equal(t, model.Admin, repo.saved.Role)
	assert.Equal(t, "local-admin@localhost", repo.saved.Email)
	assert.True(t, repo.saved.IsActive)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(repo.saved.Password), []byte("local-admin-password")))
}

func TestEnsureAdminPromotesWithoutChangingCredentials(t *testing.T) {
	existing := &model.User{
		ID:       bson.NewObjectID(),
		Username: "ada",
		Email:    "ada@example.com",
		Password: "kept-hash",
		Role:     model.Standard,
		IsActive: false,
	}
	repo := &recordingUserRepository{byUsername: existing}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "ada", "local-admin-password", "other@example.com")
	require.NoError(t, err)
	assert.Zero(t, repo.creates)
	assert.Equal(t, 1, repo.roleWrites)
	assert.Equal(t, existing.ID.Hex(), repo.roleWriteID)
	assert.Equal(t, model.Admin, existing.Role)
	assert.Equal(t, "kept-hash", existing.Password)
	assert.Equal(t, "ada@example.com", existing.Email)
	assert.False(t, existing.IsActive)
}

func TestEnsureAdminLeavesAnExistingAdminUntouched(t *testing.T) {
	existing := &model.User{Username: "ada", Role: model.Admin, Password: "kept-hash", IsActive: false}
	repo := &recordingUserRepository{byUsername: existing}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "ada", "local-admin-password", "ada@example.com")
	require.NoError(t, err)
	assert.Zero(t, repo.creates)
	assert.Zero(t, repo.roleWrites)
	assert.Equal(t, "kept-hash", existing.Password)
	assert.False(t, existing.IsActive)
}

func TestEnsureAdminReturnsDuplicateEmail(t *testing.T) {
	repo := &recordingUserRepository{insertErr: apperr.ErrConflict}
	svc := NewUserService(repo)

	err := svc.EnsureAdmin(context.Background(), "local-admin", "local-admin-password", "taken@example.com")
	assert.ErrorIs(t, err, apperr.ErrConflict)
}

func TestListAccountsOmitsPassword(t *testing.T) {
	repo := &recordingUserRepository{users: []*model.User{{
		Username: "ada",
		Email:    "ada@example.com",
		Password: "secret-hash",
		Role:     model.Standard,
		IsActive: true,
	}}}
	svc := NewUserService(repo)

	accounts, err := svc.ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	body, err := json.Marshal(accounts)
	require.NoError(t, err)
	assert.NotContains(t, string(body), "password")
	assert.NotContains(t, string(body), "secret-hash")
	assert.Equal(t, "ada", accounts[0].Username)
}

func TestSetActiveUpdatesAnotherUser(t *testing.T) {
	targetID := bson.NewObjectID()
	repo := &recordingUserRepository{byID: &model.User{ID: targetID, Username: "ada", IsActive: true}}
	svc := NewUserService(repo)

	account, err := svc.SetActive(context.Background(), bson.NewObjectID().Hex(), targetID.Hex(), false)
	require.NoError(t, err)
	assert.Equal(t, targetID.Hex(), repo.activeWrite)
	assert.False(t, repo.activeValue)
	assert.False(t, account.IsActive)
	assert.Equal(t, "ada", account.Username)
}

func TestSetActiveRejectsSelfTarget(t *testing.T) {
	actorID := bson.NewObjectID().Hex()
	repo := &recordingUserRepository{byID: &model.User{IsActive: true}}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), actorID, actorID, false)
	assert.ErrorIs(t, err, apperr.ErrForbidden)
	assert.Empty(t, repo.activeWrite)
}

func TestSetActiveRejectsSelfTargetWithDifferentHexCase(t *testing.T) {
	targetID := bson.NewObjectID()
	repo := &recordingUserRepository{byID: &model.User{IsActive: true}}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), targetID.Hex(), strings.ToUpper(targetID.Hex()), false)
	assert.ErrorIs(t, err, apperr.ErrForbidden)
	assert.Empty(t, repo.activeWrite)
}

func TestSetActiveReturnsNotFound(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), bson.NewObjectID().Hex(), bson.NewObjectID().Hex(), true)
	assert.ErrorIs(t, err, apperr.ErrNotFound)
}

func TestSetActiveRejectsABadID(t *testing.T) {
	repo := &recordingUserRepository{}
	svc := NewUserService(repo)

	_, err := svc.SetActive(context.Background(), bson.NewObjectID().Hex(), "nope", false)
	assert.ErrorIs(t, err, apperr.ErrInvalidInput)
	assert.Empty(t, repo.activeWrite)
}
