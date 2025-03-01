package models

import (
	"database/sql"
	"todo-api/db"
)

type Todo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	UserID      int    `json:"user_id"`
}

func GetTodosByUser(userID int) ([]Todo, error) {
	rows, err := db.DB.Query("SELECT id, title, description, completed, user_id FROM todos WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := []Todo{}
	for rows.Next() {
		todo := Todo{}
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.UserID)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	return todos, nil
}

func GetTodoByID(id string) (*Todo, error) {
	row := db.DB.QueryRow("SELECT id, title, description, completed, user_id FROM todos WHERE id = ?", id)
	todo := &Todo{}
	err := row.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.UserID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return todo, err
}

func CreateTodo(todo *Todo) error {
	_, err := db.DB.Exec("INSERT INTO todos (id, title, description, completed, user_id) VALUES (?, ?, ?, ?, ?)",
		todo.ID, todo.Title, todo.Description, todo.Completed, todo.UserID)
	return err
}

func UpdateTodo(todo *Todo) error {
	_, err := db.DB.Exec("UPDATE todos SET title = ?, description = ?, completed = ? WHERE id = ?",
		todo.Title, todo.Description, todo.Completed, todo.ID)
	return err
}

func DeleteTodo(id string) error {
	_, err := db.DB.Exec("DELETE FROM todos WHERE id = ?", id)
	return err
}
