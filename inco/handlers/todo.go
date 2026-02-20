package handlers

import (
	"inco/database"
	model_todo "inco/models_todo"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTodo(c *gin.Context) {
	var todo model_todo.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&todo)
	c.JSON(http.StatusCreated, todo)
}

func GetTodos(c *gin.Context) {
	var todos []model_todo.Todo
	if todos == nil {
		c.JSON(http.StatusOK, gin.H{"message": "no todos found"})
		return
	}
	database.DB.Find(&todos)
	c.JSON(http.StatusOK, todos)
}

func UpdateTodo(c *gin.Context) {
	var todo model_todo.Todo
	if err := database.DB.First(&todo, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.BindJSON(&todo)
	database.DB.Save(&todo)
	c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {
	var todo model_todo.Todo
	if err := database.DB.First(&todo, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	database.DB.Delete(&todo)
	c.JSON(http.StatusOK, gin.H{"message": "todo deleted"})
}
