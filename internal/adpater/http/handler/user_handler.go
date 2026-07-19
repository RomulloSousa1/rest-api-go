package handler

import (
	"errors"
	"net/http"

	"github.com/RomulloSousa1/rest-api-go/internal/adpater/http/dto"
	"github.com/RomulloSousa1/rest-api-go/internal/usecase"
	"github.com/RomulloSousa1/rest-api-go/internal/usecase/user"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandle struct {
	createUserUseCase     *user.CreateUserUseCase
	getAllUserUseCase     *user.GetAllUserUseCase
	getUserByIDUseCase    *user.GetUserByIDUseCase
	getUserByEmailUseCase *user.GetUserByEmailUseCase
	updateUserUseCase     *user.UpdateUserUseCase
	deleteUserUseCase     *user.DeleteUserUseCase
}

func NewUserHandle(userUC *usecase.UserUseCases) *UserHandle {
	return &UserHandle{createUserUseCase: userUC.CreateUser, getAllUserUseCase: userUC.GetAllUser, getUserByIDUseCase: userUC.GetUserByID, getUserByEmailUseCase: userUC.GetUserByEmail, updateUserUseCase: userUC.UpdateUser, deleteUserUseCase: userUC.DeleteUser}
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

func (h *UserHandle) GetUserByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Erro ao conseguir o ID"})
		return
	}

	user, err := h.getUserByIDUseCase.Execute(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	ctx.JSON(http.StatusFound, response)
}

func (h *UserHandle) GetUserByEmail(ctx *gin.Context) {
	email := ctx.Param("email")

	if email == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Email não informado"})
		return
	}

	user, err := h.getUserByEmailUseCase.Execute(email)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	ctx.JSON(http.StatusFound, response)
}

func (h *UserHandle) GetAllUser(ctx *gin.Context) {

	users, err := h.getAllUserUseCase.Execute()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusFound, users)
}

func (h *UserHandle) UpdateUser(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": errors.New("Erro ao conseguir o ID")})
		return
	}

	var req dto.UpdateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.updateUserUseCase.Execute(id, req.Name, req.Email)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}
	ctx.JSON(http.StatusOK, response)
}

func (h *UserHandle) DeleteUser(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Erro ao pegar o ID"})
		return
	}

	err = h.deleteUserUseCase.Execute(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Usuário excluido"})
}
