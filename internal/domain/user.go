package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// User representa la entidad principal del dominio
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewUser crea una nueva instancia de User con validaciones de dominio
func NewUser(name, email string) (*User, error) {
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}

	now := time.Now()
	return &User{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// UpdateName actualiza el nombre del usuario
func (u *User) UpdateName(name string) error {
	if name == "" {
		return errors.New("name cannot be empty")
	}
	u.Name = name
	u.UpdatedAt = time.Now()
	return nil
}

// UpdateEmail actualiza el email del usuario
func (u *User) UpdateEmail(email string) error {
	if email == "" {
		return errors.New("email cannot be empty")
	}
	u.Email = email
	u.UpdatedAt = time.Now()
	return nil
}
