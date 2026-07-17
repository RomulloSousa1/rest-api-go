package handler

import (
	"net/http"
	"rest-api-go/internal/adpater/http/dto"
	"rest-api-go/internal/usecase/user"

	"github.com/gin-gonic/gin"
)

type UserHandle struct {
	createUserUseCase *user.CreateUserUseCase
}

func NewUserHandle(uc *user.CreateUserUseCase) *UserHandle {
	return &UserHandle{createUserUseCase: uc}
}

func (h *UserHandle) Create(ctx *gin.Context) {
	var req dto.CreateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newUser, err := h.createUserUseCase.Execute(req.Name, req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := dto.UserResponse{
		ID:        newUser.ID,
		Name:      newUser.Name,
		Email:     newUser.Email,
		CreatedAt: newUser.CreatedAt,
	}

	ctx.JSON(http.StatusCreated, response)
}
