package database

import (
	"log"
	"os"

	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)



func InitDb() (*pgxpool.Pool, error) {
	dbURL := os.Getenv("DB_URL")

	log.Printf("RAW DB_URL: [%q]", dbURL)
	log.Printf("DB_URL LENGTH: %d", len(dbURL))

	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatal("PARSE ERROR:", err)
	}

	log.Printf("PARSED DB: [%s]", config.ConnConfig.Database)
	log.Printf("PARSED HOST: [%s]", config.ConnConfig.Host)

	return pgxpool.NewWithConfig(context.Background(), config)
}