package user

import (
	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"
	"github.com/RomulloSousa1/rest-api-go/internal/domain/repository"
)

type GetAllUserUseCase struct {
	userRepo repository.UserRepository
}

func NewGetAllUserUseCase(repo repository.UserRepository) *GetAllUserUseCase {
	return &GetAllUserUseCase{userRepo: repo}
}

func (uc *GetAllUserUseCase) Execute() ([]*entity.User, error) {
	users, err := uc.userRepo.FindAll()
	if err != nil {
		return nil, err
	}

	return users, nil
}
