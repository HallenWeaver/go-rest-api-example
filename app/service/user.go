package service

import (
	"context"

	"github.com/HallenWeaver/go-rest-api-example/app/model"
	"github.com/HallenWeaver/go-rest-api-example/app/repository"
)

type IUserService interface {
	CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error)
	LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error)
}

type UserService struct {
	UserRepository repository.IUserRepository
}

func NewUserService(userRepository repository.IUserRepository) *UserService {
	return &UserService{UserRepository: userRepository}
}

func (us *UserService) CreateUser(ctx context.Context, newUser model.User, role model.UserRole) (*model.User, error) {
	return us.UserRepository.CreateUser(ctx, newUser, role)
}

func (us *UserService) LoginUser(ctx context.Context, loginUser model.TokenRequest) (*model.User, error) {
	return us.UserRepository.LoginUser(ctx, loginUser)
}
