package services

import (
	"errors"
	"todo-api/models"
)

func CanAccessTodo(todo *models.Todo, userID int, userRole string) bool {
	return todo.UserID == userID || userRole == "admin"
}

func GetUserTodos(userID int) ([]models.Todo, error) {
	return models.GetTodosByUser(userID)
}

func GetTodoByIDIfAuthorized(id string, userID int, role string) (*models.Todo, error) {
	todo, err := models.GetTodoByID(id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, errors.New("todo not found")
	}
	if !CanAccessTodo(todo, userID, role) {
		return nil, errors.New("unauthorized")
	}
	return todo, nil
}

func CreateNewTodo(todo *models.Todo) error {
	return models.CreateTodo(todo)
}

func UpdateTodoIfAuthorized(todo *models.Todo, userID int, role string) error {
	existing, err := models.GetTodoByID(todo.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("todo not found")
	}
	if !CanAccessTodo(existing, userID, role) {
		return errors.New("unauthorized")
	}
	return models.UpdateTodo(todo)
}

func DeleteTodoIfAuthorized(id string, userID int, role string) error {
	todo, err := models.GetTodoByID(id)
	if err != nil {
		return err
	}
	if todo == nil {
		return errors.New("todo not found")
	}
	if !CanAccessTodo(todo, userID, role) {
		return errors.New("unauthorized")
	}
	return models.DeleteTodo(id)
}
