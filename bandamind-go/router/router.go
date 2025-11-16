package router

import (
	"bandamind/controller"
	"bandamind/middleware"
	"github.com/gin-gonic/gin"
)

func CollectRouter(r *gin.Engine) *gin.Engine {
	r.Use(middleware.CORSMiddleware())
	//登录注册路由组
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", controller.Register)
		auth.POST("/login", controller.Login)
		auth.GET("/info", middleware.AuthMiddleware(), controller.Info)
	}

	// 学生路由组
	student := r.Group("/api/student")
	{
		student.POST("/register", middleware.AuthMiddleware(), middleware.StudentAuthMiddleware(), controller.StudentRegister)
		student.GET("/search", middleware.AuthMiddleware(), controller.StudentSearch)
		student.POST("/update", middleware.AuthMiddleware(), middleware.StudentAuthMiddleware(), controller.UpdateStudent)
		student.GET("/list", controller.GetStudentList)
		student.DELETE("/delete", middleware.AuthMiddleware(), middleware.StudentAuthMiddleware(), controller.DeleteStudent)
	}

	return r
}
