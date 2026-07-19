package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Name     string `json:"name" biding:"required"`
	Email    string `json:"email" biding:"required,email"`
	Password string `json:"password" biding:"required,min=8"`
}

type GetUserByIDRequest struct {
	ID uuid.UUID `json:"id" biding:"required"`
}

type GetUserByEmailRequest struct {
	Email string `json:"email" biding:"required"`
}

type UpdateUserRequest struct {
    Name  string `json:"name"  binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
