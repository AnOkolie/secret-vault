package repository

import (
	"context"
	"time"

	"github.com/AnOkolie/secret-vault/models"
	"github.com/jackc/pgx/v5/pgxpool"
)


func AddSecret(pool *pgxpool.Pool, secret *models.Secrets) (*models.Secrets,error){
	var ctx context.Context
	var cancel context.CancelFunc

	//release resources after 5 seconds
	ctx,cancel = context.WithTimeout(context.Background(),5*time.Second) 
	defer cancel()

	var query string = `Insert INTO secrets(Value) values($1), value`
	var newSecret models.Secrets

	err := pool.QueryRow(ctx,query,secret.Value).Scan(
		&newSecret.ID,
		&newSecret.Value,
	)
	if err != nil{
		return nil,err
	}
	return &newSecret,nil
}