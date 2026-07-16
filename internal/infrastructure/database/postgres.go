package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func Connect() *sql.DB {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("Url Database não definida")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Erro ao conectar ao banco:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Banco não está respondendo:", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	log.Println("Conectado ao Banco de dados no Supabase!")
	return db
}
