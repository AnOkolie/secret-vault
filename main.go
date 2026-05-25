package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/AnOkolie/secret-vault/database"
	"github.com/AnOkolie/secret-vault/handlers/secrets"
	"github.com/AnOkolie/secret-vault/handlers/users"
)

func main() {
	_ = godotenv.Load() // MUST be first

	router := gin.Default()
	router.SetTrustedProxies(nil)

	pool, err := database.InitDb()
	if err != nil {
		log.Fatal("error connecting to db:", err)
	}

	router.POST("/api/auth/register", users.CreateUserHandler(pool))
	router.POST("/api/auth/login", users.LoginUserHandler(pool))
	router.POST("/api/secret", secrets.CreateSecretsHandler(pool))
	router.GET("/api/secret/:id", secrets.GetSecretsHandler(pool))
	router.GET("/api/secret/user/:user_id", secrets.GetSecretsByUserIdHandler(pool))
	router.DELETE("/api/secret/:id", secrets.DeleteSecretsHandler(pool))

	router.Run()
}

/*
Trusted proxies give us a source of truth for the client IP address. 
If we set it to nil, it means that we trust all proxies and we will use the 
X-Forwarded-For header to get the client IP address. 
This is useful when our server is behind a proxy or load balancer that forwards the client IP 
address in the X-Forwarded-For header. However, if we set it to nil, it also means that we are 
vulnerable to spoofing attacks where an attacker can set the X-Forwarded-For header to any value 
they want. Therefore, it is important to only set it to nil if you are sure that your server is 
behind a trusted proxy or load balancer.
*/