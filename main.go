package main

import (
	"studentapi/middleware"
	"studentapi/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.Use(middleware.Logger())

	r.Use(middleware.Auth())

	r.Use(middleware.CORS())

	routes.SetupRoutes(r)

	r.Run(":8080")
}
