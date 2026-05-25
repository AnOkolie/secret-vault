package repository

import (
	"context"
	"log"
	"time"

	"github.com/AnOkolie/secret-vault/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUser(pool *pgxpool.Pool, user *models.Users) (*models.Users, error){
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	var query string = `INSERT INTO users (id, name, password, email, created_at) VALUES ($1, $2, $3, $4, $5)`
	//perform the insert query
	err := pool.QueryRow(ctx,query,user.Id,user.Name,user.Password,user.Email,user.Created_at).Scan(&user.Id)
	if err != nil {
		log.Fatalf(err.Error())
		return nil, err
	}
	return user, nil
}

//Get user by their email
func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.Users, error){
	var ctx context.Context
	var cancel context.CancelFunc

	//timeout after 5 seconds => ralease db resources
	ctx,cancel = context.WithTimeout(context.Background(), 5*time.Second);
	defer cancel()
	var query string = `SELECT id, email, name, created_at FROM users WHERE email = $1`
	var user models.Users

	//QueryRow executes the query, the Scan method injects the results into the user var defined above
	err := pool.QueryRow(ctx,query,email).Scan(
		&user.Id,
		&user.Email,
		&user.Name,
		&user.Created_at,
	)
	if(err != nil){
		return nil,err
	}
	return &user,nil
}

func GetUserById(pool *pgxpool.Pool, id string) (*models.Users, error){
	var ctx context.Context
	var cancel context.CancelFunc

	ctx,cancel = context.WithTimeout(context.Background(), 5*time.Second);
	defer cancel()

	var query string = `Select * FROM users where id = $1`
	var user models.Users
	err := pool.QueryRow(ctx,query,id).Scan(
		&user.Id,
		&user.Name,
		&user.Email,
		&user.Created_at,
	)
	if(err != nil){
		return nil,err
	}
	return &user,nil
}