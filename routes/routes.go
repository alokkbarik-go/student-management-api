package routes

import (
	"studentapi/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	student := r.Group("/students")

	{
		student.GET("", handlers.SearchStudent)
		student.GET("/:id", handlers.GetStudents)
		student.POST("", handlers.PostStudent)
		student.PUT("/:id", handlers.PutStudent)
		student.DELETE("/:id", handlers.DeleteStudent)
	}
	teacher := r.Group("/teachers")
	{
		teacher.GET("", handlers.GetTeachers)
		teacher.GET("/:id", handlers.GetTeachers)
		teacher.POST("", handlers.PostTeacher)
		teacher.PUT("/:id", handlers.PutTeacher)
		teacher.DELETE("/:id", handlers.DeleteTeacher)
	}
}
