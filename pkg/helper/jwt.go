package helper

import (
	"time"

	"github.com/golang-jwt/jwt"
)

func GenerateJwtToken(id interface{}, expired int64, jwtSecret []byte, additionalClaims map[string]interface{}) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	jwtClaims := token.Claims.(jwt.MapClaims)
	jwtClaims["id"] = id
	jwtClaims["exp"] = expired

	if expired == 0 {
		jwtClaims["exp"] = time.Now().Add(time.Hour * 24 * 360).Unix()
	}

	for key, value := range additionalClaims {
		jwtClaims[key] = value
	}

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, err
}
