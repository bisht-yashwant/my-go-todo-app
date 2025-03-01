// File: handlers/todo.go
package handlers

import (
	"net/http"
	"todo-api/models"
	"todo-api/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// @Summary Get TODOs for the authenticated user
// @Tags    todos
// @Security BearerAuth
// // @Produce json
// @Success 200 {array} models.Todo
// @Failure 401 {object} map[string]string
// @Router /todos [get]
func GetTodos(c *gin.Context) {
	userID := c.GetInt("user_id")
	todos, err := services.GetUserTodos(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch todos"})
		return
	}
	c.JSON(http.StatusOK, todos)
}

// @Summary Create new TODO item
// @Accept json
// @Tags    todos
// @Security BearerAuth
// // @Produce json
// @Param todo body models.Todo true "TODO item"
// @Success 201 {object} models.Todo
// @Failure 400,401 {object} map[string]string
// @Router /todos [post]
func CreateTodo(c *gin.Context) {
	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo.ID = uuid.NewString()
	todo.UserID = c.GetInt("user_id")
	if err := services.CreateNewTodo(&todo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"})
		return
	}
	c.JSON(http.StatusCreated, todo)
}

// @Summary Get specific TODO item
// @Tags    todos
// @Security BearerAuth
// // @Produce json
// @Param id path string true "TODO ID"
// @Success 200 {object} models.Todo
// @Failure 401,404 {object} map[string]string
// @Router /todos/{id} [get]
func GetTodoByID(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetInt("user_id")
	role := c.GetString("role")

	todo, err := services.GetTodoByIDIfAuthorized(id, userID, role)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, todo)
}

// @Summary Update TODO item
// @Accept json
// @Tags    todos
// @Security BearerAuth
// // @Produce json
// @Param id path string true "TODO ID"
// @Param todo body models.Todo true "Updated TODO"
// @Success 200 {object} models.Todo
// @Failure 400,401 {object} map[string]string
// @Router /todos/{id} [put]
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetInt("user_id")
	role := c.GetString("role")

	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	todo.ID = id
	if err := services.UpdateTodoIfAuthorized(&todo, userID, role); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, todo)
}

// @Summary Delete TODO item
// @Tags    todos
// @Security BearerAuth
// // @Produce json
// @Param id path string true "TODO ID"
// @Success 200 {object} map[string]string
// @Failure 401,404 {object} map[string]string
// @Router /todos/{id} [delete]
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetInt("user_id")
	role := c.GetString("role")

	if err := services.DeleteTodoIfAuthorized(id, userID, role); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "TODO deleted"})
}
