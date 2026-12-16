package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"unicode/utf8"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

// compareHash is replaced in tests to observe password checks.
var compareHash = bcrypt.CompareHashAndPassword

// dummyPasswordHash is a cost-12 bcrypt hash of a fixed string. Unknown
// usernames are compared against it so the first such login does not also
// generate a hash. The cost lives in the hash prefix.
const dummyPasswordHash = "$2a$12$oxLBWyPjwgEJ8EEl/tfOm.1qRHHR2mypFCClxN1fUhfI.jZtc75vC"

const (
	minPasswordLength = 8
	maxPasswordLength = 72
	maxUsernameLength = 64
	maxEmailLength    = 254
	passwordHashCost  = 12
)

type IUserService interface {
	CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error)
	LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error)
	ConfirmActive(ctx context.Context, userID string) (model.UserRole, error)
	EnsureAdmin(ctx context.Context, username, password, email string) error
	ListAccounts(ctx context.Context) ([]model.Account, error)
	SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error)
}

type UserService struct {
	UserRepository repository.IUserRepository
}

func NewUserService(userRepository repository.IUserRepository) *UserService {
	return &UserService{UserRepository: userRepository}
}

func (us *UserService) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	if err := validateNewUser(newUser); err != nil {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), passwordHashCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return nil, fmt.Errorf("%w: password must be at most %d bytes", apperr.ErrInvalidInput, maxPasswordLength)
		}
		return nil, err
	}

	newUser.Password = string(hashed)
	newUser.Role = role
	newUser.IsActive = true

	stored, err := us.UserRepository.CreateUser(ctx, newUser, role)
	if err != nil {
		return nil, err
	}
	returned := *stored
	returned.Password = ""
	return &returned, nil
}

func (us *UserService) LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error) {
	user, err := us.UserRepository.FindByUsername(ctx, loginUser.Username)
	if errors.Is(err, apperr.ErrNotFound) {
		_ = compareHash([]byte(dummyPasswordHash), []byte(loginUser.Password))
		return nil, apperr.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if err := compareHash([]byte(user.Password), []byte(loginUser.Password)); err != nil {
		return nil, apperr.ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, apperr.ErrInvalidCredentials
	}
	returned := *user
	returned.Password = ""
	return &returned, nil
}

// ConfirmActive reports whether userID still belongs to an active account.
// A missing or inactive account is invalid credentials. Other errors are returned as-is.
func (us *UserService) ConfirmActive(ctx context.Context, userID string) (model.UserRole, error) {
	user, err := us.UserRepository.FindByID(ctx, userID)
	if errors.Is(err, apperr.ErrNotFound) {
		return "", apperr.ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if !user.IsActive {
		return "", apperr.ErrInvalidCredentials
	}
	return user.Role, nil
}

func (us *UserService) EnsureAdmin(ctx context.Context, username, password, email string) error {
	candidate := model.User{Username: username, Password: password, Email: email}
	if err := validateNewUser(candidate); err != nil {
		return err
	}

	existing, err := us.UserRepository.FindByUsername(ctx, username)
	if errors.Is(err, apperr.ErrNotFound) {
		if _, err := us.CreateUser(ctx, candidate, model.Admin); err != nil {
			return err
		}
		slog.Info("admin user created", "username", username)
		return nil
	}
	if err != nil {
		return err
	}
	if existing.Role == model.Admin {
		return nil
	}
	if err := us.UserRepository.SetRole(ctx, existing.ID.Hex(), model.Admin); err != nil {
		return err
	}
	slog.Info("admin user promoted", "username", username)
	return nil
}

func (us *UserService) ListAccounts(ctx context.Context) ([]model.Account, error) {
	users, err := us.UserRepository.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	accounts := make([]model.Account, 0, len(users))
	for _, user := range users {
		accounts = append(accounts, accountFrom(user))
	}
	return accounts, nil
}

func (us *UserService) SetActive(ctx context.Context, actorID, targetID string, active bool) (model.Account, error) {
	if actorID == "" || targetID == "" {
		return model.Account{}, fmt.Errorf("%w: id is required", apperr.ErrInvalidInput)
	}
	targetOID, err := bson.ObjectIDFromHex(targetID)
	if err != nil {
		return model.Account{}, fmt.Errorf("%w: id", apperr.ErrInvalidInput)
	}
	if actorOID, err := bson.ObjectIDFromHex(actorID); err == nil && actorOID == targetOID {
		return model.Account{}, apperr.ErrForbidden
	}
	user, err := us.UserRepository.SetActive(ctx, targetID, active)
	if err != nil {
		return model.Account{}, err
	}
	return accountFrom(user), nil
}

func accountFrom(user *model.User) model.Account {
	return model.Account{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
		IsActive: user.IsActive,
	}
}

func validateNewUser(user model.User) error {
	if user.Email == "" {
		return fmt.Errorf("%w: email is required", apperr.ErrInvalidInput)
	}
	if utf8.RuneCountInString(user.Email) > maxEmailLength {
		return fmt.Errorf("%w: email is too long", apperr.ErrInvalidInput)
	}
	if _, err := mail.ParseAddress(user.Email); err != nil {
		return fmt.Errorf("%w: email: %w", apperr.ErrInvalidInput, err)
	}
	if user.Username == "" {
		return fmt.Errorf("%w: username is required", apperr.ErrInvalidInput)
	}
	if utf8.RuneCountInString(user.Username) > maxUsernameLength {
		return fmt.Errorf("%w: username is too long", apperr.ErrInvalidInput)
	}
	if utf8.RuneCountInString(user.Password) < minPasswordLength {
		return fmt.Errorf("%w: password must be at least %d characters", apperr.ErrInvalidInput, minPasswordLength)
	}
	if len(user.Password) > maxPasswordLength {
		return fmt.Errorf("%w: password must be at most %d bytes", apperr.ErrInvalidInput, maxPasswordLength)
	}
	return nil
}
