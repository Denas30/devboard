package domain

import "time"

// User representa una cuenta de usuario de DevBoard.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    time.Time
	UpdateAt     time.Time
}

// NewUser crea un usuario con sus datos y fechas iniciales.
func NewUser(email, name, PasswordHash string) *User {
	now := time.Now()
	return &User{
		Email:        email,
		Name:         name,
		PasswordHash: PasswordHash,
		CreatedAt:    now,
		UpdateAt:     now,
	}
}

// Isvalid verifica las invariantes de un usuario (email y name con string vacio)
func (u *User) Isvalid() bool {
	return u.Email != "" && u.Name != ""
}
