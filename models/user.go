package models

import (
	"database/sql"
	"todo-api/db"
)

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"`
	Role     string `json:"role"`
}

func GetUserByEmail(email string) (*User, error) {
	row := db.DB.QueryRow("SELECT id, email, password, role FROM users WHERE email = ?", email)
	user := &User{}
	err := row.Scan(&user.ID, &user.Email, &user.Password, &user.Role)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func CreateUser(email, hashedPassword, role string) (int64, error) {
	res, err := db.DB.Exec("INSERT INTO users (email, password, role) VALUES (?, ?, ?)", email, hashedPassword, role)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
