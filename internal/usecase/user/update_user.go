package user

import (
	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"
	"github.com/RomulloSousa1/rest-api-go/internal/domain/repository"

	"github.com/google/uuid"
)

type UpdateUserUseCase struct {
	userRepo repository.UserRepository
}

func NewUpdateUserUseCase(repo repository.UserRepository) *UpdateUserUseCase {
	return &UpdateUserUseCase{userRepo: repo}
}

func (uc *UpdateUserUseCase) Execute(id uuid.UUID, name, email string) (*entity.User, error) {

	user, err := uc.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	user.Name = name
	user.Email = email

	if err := uc.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}
