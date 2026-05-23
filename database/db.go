package store

import (
	"os"

	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)



func initDb() (*pgxpool.Pool, error){
	return pgxpool.New(context.Background(), os.Getenv("DB_URL"))
}