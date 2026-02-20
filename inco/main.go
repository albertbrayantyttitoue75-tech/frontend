package main

import (
	"fmt"
	"inco/auth"
	"inco/database"
	"inco/handlers"
	"inco/models"
	model_todo "inco/models_todo"
	"inco/routes/task_routes"

	"inco/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Projet OK")
	task_routes.Test()
	database.Connect()
	r := gin.Default()
	database.DB.AutoMigrate(&models.User{}, &model_todo.Todo{})
	// Routes Auth
	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", auth.Register)
		authRoutes.POST("/login", auth.Login)
	}
	TodoRoutes := r.Group("/todos")
	{
		TodoRoutes.Use(middleware.AuthRequired())
		TodoRoutes.POST("/createTodo", handlers.CreateTodo)
		TodoRoutes.GET("/showTodos", handlers.GetTodos)
		TodoRoutes.PUT("/:id", handlers.UpdateTodo)
		TodoRoutes.DELETE("/:id", handlers.DeleteTodo)
	}
	r.Run(":8080")
}
