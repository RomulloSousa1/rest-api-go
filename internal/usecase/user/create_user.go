package user

import (
	"errors"

	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"
	"github.com/RomulloSousa1/rest-api-go/internal/domain/repository"
)

type CreateUserUseCase struct {
	userRepo repository.UserRepository
}

func NewCreateUserUseCase(repo repository.UserRepository) *CreateUserUseCase {
	return &CreateUserUseCase{userRepo: repo}
}

func (uc *CreateUserUseCase) Execute(name, email, password string) (*entity.User, error) {
	existing, _ := uc.userRepo.FindByEmail(email)
	if existing != nil {
		return nil, errors.New("Email já cadastrado")
	}

	user, err := entity.NewUser(name, email, password)
	if err != nil {
		return nil, err
	}

	if err := uc.userRepo.Save(user); err != nil {
		return nil, err
	}

	return user, nil
}
