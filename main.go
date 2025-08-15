// Package main
package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/decyy/chatapplication/network"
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

func main() {

	dbURL := "postgres://postgres:tete@localhost:5432/messages?sslmode=disable"

	database, err := sql.Open("postgres", dbURL)
	errHandler(err)

	defer database.Close()

	router := http.NewServeMux()
	WebSocketHandler := network.WebSocketHandler{Upgrader: upgrader, Database: database}
	router.Handle("/ws", WebSocketHandler)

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
