package usecase

import (
	"errors"
	"golang-rest-api/internal/entity"
	"golang-rest-api/internal/repository"
	"log"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Login(string, string) (string, error)
	Register(string, string, string) error
}

type authUsecase struct {
	repo      repository.UserRepository
	jwtSecret string
}

func NewAuthUsecase(repo repository.UserRepository, jwtSecret string) AuthUsecase {
	return &authUsecase{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (a *authUsecase) Login(username, password string) (string, error) {
	return "token123", nil
}

func (a *authUsecase) Register(email string, username string, password string) error {
	findUser, _ := a.repo.GetByEmail(email)
	if findUser != nil {
		return errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}

	user := &entity.User{
		Username:       username,
		Email:          email,
		PasswordUser:   string(password),
		PasswordCrypto: string(hashedPassword),
	}

	err = a.repo.Register(user)
	log.Println("REGISTER ERROR:", err) 
	if err != nil {
		return errors.New("failed to register user")
	}

	return nil
}
