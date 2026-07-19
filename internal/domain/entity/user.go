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

	id, err := uuid.NewV7()
	if err != nil {
		return nil, errors.New("Erro ao gerar o id")
	}

	

	return &User{ID: id, Name: name, Email: email, Password: password}, nil
}
