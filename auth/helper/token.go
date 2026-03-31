package helper

import (
	"auth/config"
	"auth/entity"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JWTClaims struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	jwt.RegisteredClaims
}

func GenerateToken(user *entity.User) (string, error) {

	var mySigningKey = []byte(config.ENV.SecretKey)

	claims := JWTClaims{
		user.ID,
		user.Name,
		jwt.RegisteredClaims{
			Issuer:    config.ENV.ISS,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(60 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	ss, err := token.SignedString(mySigningKey)
	log.Print(mySigningKey)
	log.Printf("SecretKey: '%s'", config.ENV.SecretKey)

	return ss, err
}
