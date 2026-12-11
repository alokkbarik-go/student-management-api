package middleware

import "github.com/gin-gonic/gin"

func CORS() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		origin := ctx.GetHeader("Origin")

		if origin == "http://localhost:3000" {
			ctx.Header("Access-Control-Allow-Origin", origin)
			ctx.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE")
			ctx.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		}
		ctx.Next()
	}
}
