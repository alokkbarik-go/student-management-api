package handlers

import (
	"net/http"
	"strconv"
	"studentapi/models"

	"github.com/gin-gonic/gin"
)

func SearchStudent(ctx *gin.Context) {
	name := ctx.Query("name")
	if name == "" {
		ctx.JSON(http.StatusOK, models.Students)
		return
	}
	for _, student := range models.Students {
		if student.Name == name {
			ctx.JSON(http.StatusOK, student)
			return
		}
	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"Message": "Student Not Found",
	})
}

func GetStudents(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Id",
		})
		return
	}
	for _, student := range models.Students {
		if student.ID == id {
			ctx.JSON(http.StatusOK, student)
			return
		}
	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"message": "Student Not Found",
	})
}
func PutStudent(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Id",
		})
		return
	}
	var req models.UpdateStudentRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Json",
		})
		return
	}

	for i, student := range models.Students {
		if student.ID == id {
			models.Students[i].Name = req.Name

			ctx.JSON(http.StatusOK, models.Students[i])
			return
		}

	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"Message": "Student Not Found",
	})

}
func DeleteStudent(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid ID",
		})
		return
	}
	for i, student := range models.Students {
		if student.ID == id {
			models.Students = append(models.Students[:i], models.Students[i+1:]...)
			ctx.JSON(http.StatusOK, gin.H{
				"message": "Student Deleted",
			})
			return
		}
	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"message": "Student NOt Found",
	})
}

func PostStudent(ctx *gin.Context) {
	var req models.CreateStudent
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Json",
		})
		return
	}
	if req.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Name Required",
		})
		return
	}
	newStudent := models.Student{
		ID:   len(models.Students) + 1,
		Name: req.Name,
	}
	models.Students = append(models.Students, newStudent)
	ctx.JSON(http.StatusCreated, newStudent)
}
