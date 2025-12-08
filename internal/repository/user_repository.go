package repository

import (
	"golang-rest-api/internal/entity"
)

type UserRepository interface {
	// All() ([]entity.User, error)
	Register(*entity.User) error
	GetByEmail(string) (*entity.User, error)
}
