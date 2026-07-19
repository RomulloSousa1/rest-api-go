package user

import (
	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"
	"github.com/RomulloSousa1/rest-api-go/internal/domain/repository"
)

type GetUserByEmailUseCase struct {
	userRepo repository.UserRepository
}

func NewGetUserByEmailUseCase(repo repository.UserRepository) *GetUserByEmailUseCase {
	return &GetUserByEmailUseCase{userRepo: repo}
}

func (uc *GetUserByEmailUseCase) Execute(email string) (*entity.User, error) {
	user, err := uc.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}

	return user, nil
}
