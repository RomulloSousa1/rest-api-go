package main

import (
	"log"
	httpRouter "rest-api-go/internal/adpater/http"
	"rest-api-go/internal/infrastructure/database"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Sem arquivo .env definido")
	}

	db := database.Connect()
	defer db.Close()

	r := httpRouter.SetupRouter()

	r.Run(":8000")
}
