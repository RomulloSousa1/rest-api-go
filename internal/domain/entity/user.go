package entity

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	Name      string
	Email     string
	Password  string
	CreatedAt time.Time
}

func NewUser(name, email, password string) (*User, error) {
	if name == "" {
		return nil, errors.New("Nome é obrigatório")
	}
	if email == "" {
		return nil, errors.New("Email é obrigatório")
	} else if !strings.Contains(email, "@") {
		return nil, errors.New("Email é inválido")
	}
	if len(password) < 8 {
		return nil, errors.New("Senha menor que 8 caracteres")
	}

	return &User{ID: uuid.New(), Name: name, Email: email, Password: password, CreatedAt: time.Now()}, nil
}
