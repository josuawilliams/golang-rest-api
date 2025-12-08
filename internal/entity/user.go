package entity

type User struct {
	ID             string `json:"id" db:"id"`
	Username       string `json:"username" db:"username"`
	Email          string `json:"email" db:"email"`
	PasswordUser   string `json:"password_user" db:"password_user"`
	PasswordCrypto string `json:"password_crypto" db:"password_crypto"`
	CreatedAt      string `json:"created_at" db:"created_at"`
	UpdatedAt      string `json:"updated_at" db:"updated_at"`
}


type RegisterParams struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}