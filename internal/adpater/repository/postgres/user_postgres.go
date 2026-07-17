package postgres

import (
	"database/sql"
	"errors"
	"rest-api-go/internal/domain/entity"
	"rest-api-go/internal/domain/repository"

	"github.com/google/uuid"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) repository.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Save(user *entity.User) error {
	return nil
}

func (r *userRepository) FindByID(id uuid.UUID) (*entity.User, error) {
	return nil, nil
}

func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	return nil, errors.New("Usuário não encontrado")
}

func (r *userRepository) FindAll() ([]*entity.User, error) {
	return nil, nil
}

func (r *userRepository) Update(user *entity.User) error {
	return nil
}

func (r *userRepository) Delete(id uuid.UUID) error {
	return nil
}
