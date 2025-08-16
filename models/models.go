// Package models
package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/pkg/errors"
)

type User struct {
	ID       int
	Username string
}

func (user User) HandleUser(db *sql.DB) (id int) {
	if id, err := user.CheckUser(db); err != nil {
		lastInsert, _ := user.CreateUser(db)
		return lastInsert
	} else {
		fmt.Println("Succesful return of fresh id")
		return id
	}
}

func (user User) CheckUser(db *sql.DB) (int, error) {
	var id int
	err := db.QueryRow(`SELECT id FROM users WHERE username = $1`, user.Username).Scan(&id)

	if err == sql.ErrNoRows {
		return 0, err

	} else if err != nil {
		return 0, err

	}
	return id, nil
}

func (user User) CreateUser(db *sql.DB) (int, error) {
	birthDate := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	if user.Username != "" {
		var lastInsertID int
		db.QueryRow("INSERT INTO users (username, birth_date) VALUES($1, $2) RETURNING id", user.Username, birthDate).Scan(&lastInsertID)
		return lastInsertID, nil
	} else {
		log.Println("Username was invalid")
		return 0, errors.Errorf("Username invalid")
	}
}

type Message struct {
	ID      int    `json:"ID"`
	Content string `json:"Content"`
	User    User   `json:"User"`
	RoomID  int    `json:"RoomID"`
}

func (msg Message) InsertMessageIntoDB(db *sql.DB) error {
	query := `INSERT INTO messages (content, userID, roomID) VALUES ($1, $2, $3)`

	_, err := db.Exec(query, msg.Content, msg.User.ID, msg.RoomID)

	if err != nil {
		log.Println(err)
	}

	return err
}

type Room struct {
	ID       int
	Name     string
	JoinCode int
}

type RoomList struct {
	User User
	Room Room
}
