package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Auth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := ctx.GetHeader("Authorization")

		if token == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "Unauthorized",
			})
			ctx.Abort()
			return
		}
		token = strings.TrimPrefix(token, "Bearer ")
		claims := jwt.MapClaims{}
		_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {

			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte("my-secret-key"), nil

		})
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid Token",
			})
			ctx.Abort()
			return
		}
		userId := claims["userId"]
		role := claims["role"]

		fmt.Println("User ID:", userId)
		fmt.Println("Role:", role)

		if role != "teacher" {
			fmt.Println("Access denied")
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
