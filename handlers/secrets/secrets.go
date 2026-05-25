package secrets

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AnOkolie/secret-vault/models"
	"github.com/AnOkolie/secret-vault/repository"
)

type AddSecret struct{
	Value string `json:"id" binding:"required"`
}

type GetSecret struct{
	ID string `json:"id" binding:"required"`
}

type DeleteSecret struct{
	ID string `json:"id" binding:"required"`
}

func CreateSecretsHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		var sec AddSecret
		if err := c.BindJSON(&sec); err != nil{
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		if(sec.Value == ""){
			c.JSON(http.StatusBadRequest,gin.H{"error": "Missing secret Value"})
			return
		}
		secret := &models.Secrets{
			Value: sec.Value,
		}
		createdSecret,err := repository.AddSecret(pool,secret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		c.JSON(http.StatusCreated, createdSecret)
	}
}

func GetSecretsHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		var req GetSecret
		if err := c.BindJSON(&req); err != nil{
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		if(req.ID == ""){
			c.JSON(http.StatusBadRequest,gin.H{"error": "Missing secret ID"})
			return
		}
		retrievedSecret,err := repository.GetSecretById(pool,req.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve secret"})
			return
		}
		c.JSON(http.StatusOK, retrievedSecret)
	}
}

func GetSecretsByUserIdHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		var req GetSecret
		if err := c.BindJSON(&req); err != nil{
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		if(req.ID == ""){
			c.JSON(http.StatusBadRequest,gin.H{"error": "Missing secret ID"})
			return
		}
		retrievedSecret,err := repository.GetSecretsByUserId(pool,req.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve secret"})
			return
		}
		c.JSON(http.StatusOK, retrievedSecret)
	}
}

func DeleteSecretsHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		var req DeleteSecret
		if(req.ID == ""){
			c.JSON(http.StatusBadRequest, gin.H{"error": "Id is missing"})
		}
		secrets,err := repository.GetSecretById(pool,req.ID)
		if(err != nil){
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server error"})
		}
		if secrets == nil{
			c.JSON(http.StatusNotFound, gin.H{"error": "Secret not found"})
			return
		}
		err = repository.DeleteSecret(pool,req.ID)
		if err != nil{
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete secret"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Secret deleted successfully"})
	}
}