package users

import (
	"log"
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

type LoginRequest struct{
	Email string `json:"email" binding:"required"`
	Password string  `json:"password" binding:"required"`
}

func CreateUserHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		log.Println("req:",req)

		if len(req.Password) < 6 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 6 characters long"})
			return
		}

		hashPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}

		user := &models.Users{
			Name:     req.Name,
			Email:    req.Email,
			Password: string(hashPassword),
		}

		createdUser, err := repository.CreateUser(pool, user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		accessToken,err := CreateToken(createdUser)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create access token"})
			return
		}
		
		c.JSON(http.StatusCreated, gin.H{
			"id":    createdUser.Id,
			"name":  createdUser.Name,
			"email": createdUser.Email,
			"accessToken": accessToken,
		})
	}
}

func LoginUserHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		var req *LoginRequest

		if err := c.BindJSON(&req); err != nil{
			//if there is an error in the request body, return a bad request status code with the error message
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		if(req.Email == "" || req.Password == ""){
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
		}
		
		var returnedUser *models.Users
		returnedUser,err := repository.GetUserByEmail(pool, req.Email)
		
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to complete login request"})
			return
		}
		accessToken,err := CreateToken(returnedUser)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create access token"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"id":    returnedUser.Id,
			"name":  returnedUser.Name,
			"email": returnedUser.Email,
			"accessToken": accessToken,
		})
	}
}