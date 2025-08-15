// Package main
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WebSocketHandler(w http.ResponseWriter, r *http.Request) {

	conn, err := upgrader.Upgrade(w, r, nil)
	errHandler(err)

	defer conn.Close()

	for {
		messageType, content, err := conn.ReadMessage()
		fmt.Println(string(content))
		errHandler(err)

		if err := conn.WriteMessage(messageType, content); err != nil {
			log.Println(err)
			return
		}

	}
}

func main() {
	dbURL := "postgres://postgres:tete@localhost:5432/messages?sslmode=disable"

	database, err := sql.Open("postgres", dbURL)
	errHandler(err)

	defer database.Close()

	router := http.NewServeMux()
	router.HandleFunc("/ws", WebSocketHandler)

	server := http.Server{
		Addr:    ":6969",
		Handler: router,
	}

	log.Fatal(server.ListenAndServe())
}

func errHandler(err error) {
	if err != nil {
		log.Println(err)
	}
}
