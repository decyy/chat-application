// Package models
package models

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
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
		return 0, errors.Errorf("Username invalid")
	}
}

type Request struct {
	Type    string  `json:"Type"`
	Message Message `json:"Message"`
}

type Message struct {
	ID      int    `json:"ID"`
	Content string `json:"Content"`
	User    User   `json:"User"`
	Room    Room   `json:"Room"`
}

func (msg Message) InsertMessageIntoDB(db *sql.DB) error {
	query := `INSERT INTO messages (content, userID, roomID) VALUES ($1, $2, $3)`

	_, err := db.Exec(query, msg.Content, msg.User.ID, msg.Room.Name)

	if err != nil {
		log.Println(err)
	}

	return err
}

type Room struct {
	ID       int
	Name     string
	JoinCode string
}

type RetrieveResponse struct {
	Message Message
}

func (room Room) RetrieveMessages(db *sql.DB) ([]RetrieveResponse, error) {

	rows, err := db.Query(` SELECT m.content, m.userid, u.username
							FROM messages m
							JOIN users u ON m.userid = u.id
							WHERE m.roomid = $1; `, room.Name)
	if err != nil {
		log.Println("Error trying to retrieve messages via RoomID: ", err)
	}

	defer rows.Close()
	var responses []RetrieveResponse

	for rows.Next() {
		var response RetrieveResponse

		if err := rows.Scan(&response.Message.Content, &response.Message.User.ID, &response.Message.User.Username); err != nil {
			log.Println("(RetrieveMessages) Error trying to scan rows:", err)
			return responses, err
		}

		responses = append(responses, response)
	}

	return responses, nil
}

func GenerateCryptoID() string {
	bytes := make([]byte, 3)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}

func CreateRoomJoinCode(db *sql.DB) string {
	cryptoID := GenerateCryptoID()

	var id int
	err := db.QueryRow(`SELECT id FROM rooms WHERE join_code = $1`, cryptoID).Scan(&id)

	if err == sql.ErrNoRows {
		return cryptoID

	} else if err != nil {
		return "0"

	}

	return CreateRoomJoinCode(db)
}

func (room Room) HandleRoom(db *sql.DB) string {
	if joinCode, err := room.CheckRoom(db); err != nil {
		lastJoinCode, _ := room.CreateRoom(db)
		return lastJoinCode
	} else {
		return joinCode
	}
}

func (room Room) CheckRoom(db *sql.DB) (string, error) {
	var joinCode string
	err := db.QueryRow(`SELECT join_code FROM rooms WHERE name = $1`, room.Name).Scan(&joinCode)

	if err == sql.ErrNoRows {
		return "", err

	} else if err != nil {
		return "", err

	}
	return joinCode, nil
}

func (room Room) CreateRoom(db *sql.DB) (string, error) {
	birthDate := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	var lastInsertJoinCode string
	db.QueryRow("INSERT INTO rooms (name, join_code, creation_date) VALUES ($1, $2, $3) RETURNING join_code", room.Name, CreateRoomJoinCode(db), birthDate).Scan(&lastInsertJoinCode)
	return lastInsertJoinCode, nil

}

type RoomList struct {
	User User
	Room Room
}
