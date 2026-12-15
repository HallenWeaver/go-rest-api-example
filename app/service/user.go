package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"sync"
	"unicode/utf8"

	"github.com/HallenWeaver/go-rest-api-example/app/apperr"
	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
	"golang.org/x/crypto/bcrypt"
)

// compareHash is replaced in tests to observe password checks.
var compareHash = bcrypt.CompareHashAndPassword

var (
	dummyHashOnce sync.Once
	dummyHash     []byte
)

// dummyPasswordHash is compared when the username does not exist so that
// login takes about as long as a real password check.
func dummyPasswordHash() []byte {
	dummyHashOnce.Do(func() {
		hashed, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), passwordHashCost)
		if err != nil {
			panic(err)
		}
		dummyHash = hashed
	})
	return dummyHash
}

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
	ConfirmActive(ctx context.Context, userID string) error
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
		_ = compareHash(dummyPasswordHash(), []byte(loginUser.Password))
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
func (us *UserService) ConfirmActive(ctx context.Context, userID string) error {
	user, err := us.UserRepository.FindByID(ctx, userID)
	if errors.Is(err, apperr.ErrNotFound) {
		return apperr.ErrInvalidCredentials
	}
	if err != nil {
		return err
	}
	if !user.IsActive {
		return apperr.ErrInvalidCredentials
	}
	return nil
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
