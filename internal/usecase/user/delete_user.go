package user

import (
	"rest-api-go/internal/domain/repository"

	"github.com/google/uuid"
)

type DeleteUserUseCase struct {
	userRepo repository.UserRepository
}

func NewDeleteUserUseCase(repo repository.UserRepository) *DeleteUserUseCase {
	return &DeleteUserUseCase{userRepo: repo}
}

func (uc *DeleteUserUseCase) Execute(id uuid.UUID) error {
	return uc.userRepo.Delete(id)
}
