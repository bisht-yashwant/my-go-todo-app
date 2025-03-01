// File: main.go
package main

import (
	"todo-api/db"
	_ "todo-api/docs"
	"todo-api/handlers"
	"todo-api/middleware"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title       TODO API
// @version     1.0
// @description A secure TODO API with JWT and RBAC
// @host        localhost:8080
// @BasePath    /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	db.Init()
	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	auth := r.Group("/todos")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("", handlers.GetTodos)
		auth.POST("", handlers.CreateTodo)
		auth.GET(":id", handlers.GetTodoByID)
		auth.PUT(":id", handlers.UpdateTodo)
		auth.DELETE(":id", handlers.DeleteTodo)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")
}
