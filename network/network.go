// Package network
package network

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-errors/errors"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	Upgrader websocket.Upgrader
	Database *sql.DB
}

func (ws WebSocketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	conn, err := ws.Upgrader.Upgrade(w, r, nil)
	errHandler(err)

	defer conn.Close()

	for {
		messageType, content, err := conn.ReadMessage()
		errHandler(err)

		contentData := strings.SplitN(string(content), ",", 2)
		fmt.Println(contentData)

		HandleUser(ws.Database, contentData[0], contentData[1])

		if err := conn.WriteMessage(messageType, content); err != nil {
			return
		}
	}
}

func AddMessage(db *sql.DB, content string) error {
	query := `INSERT INTO messages (content) VALUES ($1)`

	_, err := db.Exec(query, content)

	if err != nil {
		log.Println(err)
	}

	return err
}

func HandleUser(db *sql.DB, username string, content string) (id int) {
	if id, err := CheckUser(db, username); err != nil {
		lastInsert, _ := CreateUser(db, username)
		return lastInsert
	} else {
		return id
	}
}

func CheckUser(db *sql.DB, username string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT id FROM users WHERE username = $1`, username).Scan(&id)

	if err == sql.ErrNoRows {
		return 0, err

	} else if err != nil {
		return 0, err

	}
	return id, nil
}

func CreateUser(db *sql.DB, username string) (int, error) {
	birthDate := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	if username != "" {
		var lastInsertID int
		db.QueryRow("INSERT INTO users (username, birth_date) VALUES($1, $2) RETURNING id", username, birthDate).Scan(&lastInsertID)
		return lastInsertID, nil
	} else {
		log.Println("Username was invalid")
		return 0, errors.Errorf("Username invalid")
	}
}

func errHandler(err error) {
	if err != nil {
		log.Println(err)
	}
}
