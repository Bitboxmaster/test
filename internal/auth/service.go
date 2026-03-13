package auth

import (
	"backend/internal/myuser"
	"errors"
)

type AuthService struct {
	UserRepo *myuser.UserRepo
}

func NewAuthService(userRepo *myuser.UserRepo) *AuthService {
	return &AuthService{UserRepo: userRepo}
}

func (service *AuthService) Register(email, password, name string) (string, error) {
	existedUser, _ := service.UserRepo.FindByEmail(email)
	if existedUser != nil {
		return "", errors.New(ErrUserExists)
	}
	user := &myuser.User{
		Email:    email,
		Password: "",
		Name:     name,
	}
	_, err := service.UserRepo.Create(user)
	if err != nil {
		return "", err
	}
	return user.Email, nil
}
