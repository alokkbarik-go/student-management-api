package handlers

import (
	"net/http"
	"studentapi/models"

	"github.com/gin-gonic/gin"
)

func Login(ctx *gin.Context) {
	var req models.LoginRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Request",
		})
		return
	}
	var loggedInUser models.User
	for _, user := range models.Users {
		if user.Username == req.Username && user.Password == req.Password {
			loggedInUser = user
			break

		}
	}
	if loggedInUser.ID == 0 {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Invalid Username of Password",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"username": req.Username,
		"password": req.Password,
	})
}
