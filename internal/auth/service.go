package auth

import (
	"backend/internal/myuser"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo *myuser.UserRepo
}

func NewAuthService(userRepo *myuser.UserRepo) *AuthService {
	return &AuthService{UserRepo: userRepo}
}
func (service *AuthService) Login(email, password string) (string, error) {
	existedUser, _ := service.UserRepo.FindByEmail(email)
	if existedUser == nil {
		return "", errors.New(ErrWC)
	}
	err := bcrypt.CompareHashAndPassword([]byte(existedUser.Password), []byte(password))
	if err != nil {
		return "", errors.New(ErrWC)
	}
	return existedUser.Email, nil
}

func (service *AuthService) Register(email, password, name string) (string, error) {
	existedUser, _ := service.UserRepo.FindByEmail(email)
	if existedUser != nil {
		return "", errors.New(ErrUserExists)
	}
	bcryptPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	user := &myuser.User{
		Email:    email,
		Password: string(bcryptPassword),
		Name:     name,
	}
	_, err = service.UserRepo.Create(user)
	if err != nil {
		return "", err
	}
	return user.Email, nil
}
