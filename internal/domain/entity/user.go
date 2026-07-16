package entity

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type User struct {
	ID       uuid.UUID
	Name     string
	Email    string
	Password string
}

func NewUser(name, email, password string) (*User, error) {
	if name == "" {
		return nil, errors.New("Nome é obrigatório")
	}
	if email == "" {
		return nil, errors.New("Email é obrigatório")
	} else if !strings.Contains(password, "@") {
		return nil, errors.New("Email é inválido")
	}
	if len(password) < 8 {
		return nil, errors.New("Senha menor que 8 caracteres")
	}

	return &User{Name: name, Email: email, Password: password}, nil
}
