package middlewares

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/victor-0x29a/school/config"
	"github.com/victor-0x29a/school/serializers"
)

func AuthByRole(role string) gin.HandlerFunc {
	if role != "admin" && role != "student" {
		panic("Invalid role provided for AuthByRole middleware")
	}

	return func(c *gin.Context) {
		if config.Config.IS_TEST_ENVIRONMENT {
			c.Next()
			return
		}

		token := c.GetHeader("Authorization")

		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, serializers.SerializeInternalError(errors.New("authorization header is required")))
			return
		}

		parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			return []byte(config.Config.APP_JWT_SECRET), nil
		})

		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if !parsedToken.Valid {
			log.Println("Invalid token: ", token)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		claims, ok := parsedToken.Claims.(jwt.MapClaims)

		if !ok {
			log.Println("Failed to parse token claims")
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		var isStudent bool = role == "student"

		if isStudent && claims["role"] == "admin" {
			c.Next()
			return
		}

		if claims["role"] != role {
			log.Printf("Unauthorized access: expected role %s, got %s", role, claims["role"])
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}
