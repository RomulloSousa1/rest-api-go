package database

import (
	"errors"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(databaseUrl string) {
	m, err := migrate.New(
		"file://internal/infrastructure/migrations",
		databaseUrl,
	)
	if err != nil {
		log.Fatal("Erro ao carregar as migrations:", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal("Erro ao rodar as migrations:", err)
	}

	log.Println("Migrations Ok!")
}
