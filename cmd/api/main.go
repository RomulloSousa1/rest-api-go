package main

import (
	"log"
	httpRouter "rest-api-go/internal/adpater/http"
	"rest-api-go/internal/adpater/http/handler"
	"rest-api-go/internal/adpater/repository/postgres"
	"rest-api-go/internal/infrastructure/database"
	"rest-api-go/internal/usecase/user"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Sem arquivo .env definido")
	}

	db := database.Connect()
	defer db.Close()

	userRepo := postgres.NewUserRepository(db)
	createUserUC := user.NewCreateUserUseCase(userRepo)
	userHandler := handler.NewUserHandle(createUserUC)

	r := httpRouter.SetupRouter(userHandler)

	r.Run(":8000")
}
