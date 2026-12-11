package handlers

import (
	"net/http"
	"strconv"
	"studentapi/models"

	"github.com/gin-gonic/gin"
)

func SearchTeacherByName(ctx *gin.Context) {
	name := ctx.Query("name")

	if name == "" {
		ctx.JSON(http.StatusOK, models.Teachers)
		return
	}
	for _, teacher := range models.Teachers {
		if teacher.Name == name {
			ctx.JSON(http.StatusOK, teacher)
			return
		}
	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"message": "Teacher Not Found",
	})

}
func GetTeachers(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Id",
		})
		return
	}
	for _, teacher := range models.Teachers {
		if teacher.ID == id {
			ctx.JSON(http.StatusOK, teacher)
			return
		}
	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"message": "Teacher Not Found",
	})
}

func PostTeacher(ctx *gin.Context) {
	var req models.CreateTeacher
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
	newTeacher := models.Teacher{
		ID:   len(models.Teachers) + 1,
		Name: req.Name,
	}
	models.Teachers = append(models.Teachers, newTeacher)
	ctx.JSON(http.StatusCreated, newTeacher)

}
func PutTeacher(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Id",
		})
		return
	}
	var req models.UpdateTeacherRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Json",
		})
		return
	}

	for i, teacher := range models.Teachers {
		if teacher.ID == id {
			models.Teachers[i].Name = req.Name

			ctx.JSON(http.StatusOK, models.Teachers[i])
			return
		}

	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"Message": "Teacher Not Found",
	})

}
func DeleteTeacher(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid ID",
		})
		return
	}
	for i, teacher := range models.Teachers {
		if teacher.ID == id {
			models.Teachers = append(models.Teachers[:i], models.Teachers[i+1:]...)
			ctx.JSON(http.StatusOK, gin.H{
				"message": " Teachers  Deleted",
			})
			return
		}
	}
	ctx.JSON(http.StatusNotFound, gin.H{
		"message": "Teacher NOt Found",
	})
}
