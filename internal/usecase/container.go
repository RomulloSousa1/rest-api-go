package usecase

import (
	"database/sql"

	"github.com/RomulloSousa1/rest-api-go/internal/adpater/repository/postgres"
	"github.com/RomulloSousa1/rest-api-go/internal/usecase/user"
)

type UserUseCases struct {
	CreateUser     *user.CreateUserUseCase
	GetAllUser     *user.GetAllUserUseCase
	GetUserByID    *user.GetUserByIDUseCase
	GetUserByEmail *user.GetUserByEmailUseCase
	UpdateUser     *user.UpdateUserUseCase
	DeleteUser     *user.DeleteUserUseCase
}

type Container struct {
	User *UserUseCases
}

func NewContainer(db *sql.DB) *Container {
	userRepo := postgres.NewUserRepository(db)

	userUseCases := &UserUseCases{
		CreateUser:     user.NewCreateUserUseCase(userRepo),
		GetAllUser:     user.NewGetAllUserUseCase(userRepo),
		GetUserByID:    user.NewGetUserByIDUseCase(userRepo),
		GetUserByEmail: user.NewGetUserByEmailUseCase(userRepo),
		UpdateUser:     user.NewUpdateUserUseCase(userRepo),
		DeleteUser:     user.NewDeleteUserUseCase(userRepo),
	}

	return &Container{
		User: userUseCases,
	}
}
