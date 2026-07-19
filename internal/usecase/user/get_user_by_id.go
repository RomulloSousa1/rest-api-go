package user

import (
	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"
	"github.com/RomulloSousa1/rest-api-go/internal/domain/repository"

	"github.com/google/uuid"
)

type GetUserByIDUseCase struct {
	userRepo repository.UserRepository
}

func NewGetUserByIDUseCase(repo repository.UserRepository) *GetUserByIDUseCase {
	return &GetUserByIDUseCase{userRepo: repo}
}

func (uc *GetUserByIDUseCase) Execute(ID uuid.UUID) (*entity.User, error) {
	user, err := uc.userRepo.FindByID(ID)
	if err != nil {
		return nil, err
	}

	return user, nil
}
