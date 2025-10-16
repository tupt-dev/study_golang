package services

import "ec_backend/internal/repository"

func NewAuthService() AuthService {
	return &authService{}
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}
