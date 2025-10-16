package services

import (
	"ec_backend/internal/domain/user"
	"ec_backend/internal/repository"
)

type CreateUserParams struct {
	Username string
	Email    string
	Birthday string
	Password string
}

type UserService interface {
	GetUser(id string) (*user.User, error)
	CreateUser(params CreateUserParams) (*user.User, error)
	UpdateUser(u *user.User) error
	DeleteUser(id string) error
}

type userService struct {
	userRepo repository.UserRepository
}

func (s *userService) GetUser(id string) (*user.User, error) {
	// Implementation goes here
	return nil, nil
}

func (s *userService) CreateUser(params CreateUserParams) (*user.User, error) {
	// Implementation goes here
	return nil, nil
}

func (s *userService) UpdateUser(u *user.User) error {
	// Implementation goes here
	return nil
}

func (s *userService) DeleteUser(id string) error {
	// Implementation goes here
	return nil
}
