package repository

import (
	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"

	"github.com/google/uuid"
)

type UserRepository interface {
	Save(user *entity.User) error
	FindByID(id uuid.UUID) (*entity.User, error)
	FindByEmail(email string) (*entity.User, error)
	FindAll() ([]*entity.User, error)
	Update(user *entity.User) error
	Delete(id uuid.UUID) error
}
