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

func GetSecretById(pool *pgxpool.Pool, id string) (*models.Secrets,error){
	var ctx context.Context
	var cancel context.CancelFunc

	ctx,cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel();

	var retrievedSecret models.Secrets
	var query string
	query = `SELECT * FROM secrets WHERE id = $1`
	err := pool.QueryRow(ctx,query,id).Scan(
		&retrievedSecret.ID,
		&retrievedSecret.Value,
	)
	if err != nil{
		return nil,err
	}
	return &retrievedSecret,nil
}

func GetSecretsByUserId(pool *pgxpool.Pool, userId string) ([]*models.Secrets,error){
	var ctx context.Context
	var cancel context.CancelFunc
	ctx,cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var retrievedSecret []*models.Secrets
	var query string = `SELECT * FROM secrets WHERE userId = $1`

	rows,err :=pool.Query(ctx,query,userId)
	if(err != nil){
		return nil,err
	}
	for rows.Next(){
		var secret models.Secrets
		if err := rows.Scan(&secret.ID, &secret.Value); err != nil{
			return nil,err
		}
		secretCopy := secret
		retrievedSecret = append(retrievedSecret, &secretCopy)
	}
	if err:= rows.Err(); err != nil{
		return nil,err
	}
	return retrievedSecret,nil
}

func DeleteSecret(pool *pgxpool.Pool, id string) error{
	var ctx context.Context
	var cancel context.CancelFunc

	ctx,cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `DELETE FROM secrets WHERE id = $1`
	_, err := pool.Exec(ctx,query,id)
	if err != nil{
		return err
	}
	return nil
}	