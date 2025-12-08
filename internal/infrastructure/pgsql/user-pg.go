package pgsql

import (
	"golang-rest-api/internal/entity"

	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	pgdb *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *userRepository {
	return &userRepository{
		pgdb: db,
	}
}

//create	
func (r *userRepository) Register(user *entity.User) (err error) {
  q := "INSERT INTO users (username, email, password_user, password_crypto, created_at, updated_at) VALUES ($1, $2, $3, $4, NOW(), NOW())"
  _, err = r.pgdb.Exec(q, user.Username, user.Email, user.PasswordUser, user.PasswordCrypto)
  return 
}

func (r *userRepository) GetByEmail(email string) (*entity.User, error) {
	var user *entity.User
	err := r.pgdb.Get(&user, "SELECT * FROM users WHERE email=$1", email)
	
	if err != nil {
		return nil, err
	}
	return user ,nil
}