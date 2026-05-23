package handlers

import (
	"net/http"

	"github.com/AnOkolie/secret-vault/models"
	"github.com/AnOkolie/secret-vault/repository"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct{
	Email string `json:"email" binding:"required"`
	Name string  `json:"name" binding:"required"`
	Password string  `json:"password" binding:"required"`

}

func CreateUserHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		var req RegisterRequest

		if err := c.BindJSON(&req); err != nil{
			//if there is an error in the request body, return a bad request status code with the error message
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}

		if(len(req.Password) < 6){
			c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 6 characters long"})
		}	
		hashPassword, error := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}

		//create a new user struct with the request data
		user := &models.Users{
			Name: req.Name,
			Email: req.Email,
			Password: string(hashPassword),
		}
		//call the CreateUser function from the repository to create a new user in the database
		createdUser, err := repository.CreateUser(pool, user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		c.JSON(http.StatusCreated, createdUser)
	}
}