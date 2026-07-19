package main

import (
	"log"
	"os"

	"github.com/RomulloSousa1/rest-api-go/internal/adpater/http"
	"github.com/RomulloSousa1/rest-api-go/internal/infrastructure/database"
	"github.com/RomulloSousa1/rest-api-go/internal/usecase"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Sem arquivo .env definido")
	}

	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		log.Fatal("Url Database não definida")
	}

	database.RunMigrations(databaseUrl)

	db := database.Connect(databaseUrl)
	defer db.Close()

	container := usecase.NewContainer(db)

	r := http.SetupRouter(container)

	r.Run(":8000")
}
