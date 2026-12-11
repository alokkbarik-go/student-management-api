package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		fmt.Println("===============================")
		fmt.Println("Method :", ctx.Request.Method)
		fmt.Println("Path   :", ctx.Request.URL.Path)

		ctx.Next()

		fmt.Println("Status :", ctx.Writer.Status())
		fmt.Println("==============================")

	}
}
