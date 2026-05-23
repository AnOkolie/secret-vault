package handlers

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


func createSecretsHandler(pool *pgxpool.Pool) gin.HandlerFunc{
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