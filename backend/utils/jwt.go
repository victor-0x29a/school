package utils

import (
	"log"

	"github.com/golang-jwt/jwt/v5"
	"github.com/victor-0x29a/school/config"
)

func GetTokenEntity(tokenString string) (*jwt.Token, map[string]interface{}, error) {
	parsedToken, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(config.Config.APP_JWT_SECRET), nil
	})

	if err != nil {
		return nil, nil, err
	}

	if !parsedToken.Valid {
		log.Println("Invalid token: ", tokenString)
		return nil, nil, jwt.ErrTokenMalformed
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)

	if !ok {
		log.Println("Failed to parse token claims")
		return nil, nil, jwt.ErrTokenMalformed
	}

	return parsedToken, claims, nil
}
