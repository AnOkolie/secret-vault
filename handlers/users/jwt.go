package users

import (
	"os"
	"time"

	"github.com/AnOkolie/secret-vault/models"
	"github.com/golang-jwt/jwt/v5"
)

var jwtkey = []byte(os.Getenv("JWT_KEY"))

func CreateToken(user *models.Users) (string,error){
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, 
        jwt.MapClaims{ 
        "payload": user, 
        "exp": time.Now().Add(time.Hour * 24).Unix(), 
        })

    tokenString, err := token.SignedString(jwtkey)
    if err != nil {
    return "", err
    }

 return tokenString, nil
}