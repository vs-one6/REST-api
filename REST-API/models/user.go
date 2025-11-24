package models

import (
	"fmt"

	"example.com/rest-api/db"
	"example.com/rest-api/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required,email"`
	Password string `binding:"required"`
}

func (u User) Save() error {
	query := `INSERT INTO users (email,password)
			VALUES (?,?);
			`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		panic("could not prepare query to insert user")
		return err
	}
	defer stmt.Close()
	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}
	result, err := stmt.Exec(u.Email, hashedPassword)
	if err != nil {
		panic("could not execute query to insert user")
		return err
	}
	userId, err := result.LastInsertId()
	u.ID = userId
	return err
}
func (u User) ValidateCredentials() error {
	query := "SELECT id,email,password FROM users WHERE email=?;"
	row := db.DB.QueryRow(query, u.Email)
	var storedPassword string
	err := row.Scan(&u.ID, &storedPassword)
	if err != nil {
		return err
	}
	passwordMatch := utils.CheckPasswordHash(u.Password, storedPassword)
	if !passwordMatch {
		return fmt.Errorf("invalid credentials")
	}
	return nil
}
