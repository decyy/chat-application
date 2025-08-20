// Package main
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/decyy/chatapplication/network"
	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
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
	if err := godotenv.Load("./.env"); err != nil {
		log.Fatal("Failed loading env variables")
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@localhost:5432/messages?sslmode=disable", os.Getenv("dbUser"), os.Getenv("dbPW"))

	serverHub := network.NewServer()
	database, err := sql.Open("postgres", dbURL)

	if err != nil {
		log.Println("Error opening database:", err)
	}

	defer database.Close()

	router := http.NewServeMux()
	WebSocketHandler := network.WebSocketHandler{Upgrader: upgrader, Server: serverHub, Database: database}
	router.Handle("/ws", WebSocketHandler)

	server := http.Server{
		Addr:    ":6969",
		Handler: router,
	}

	log.Fatal(server.ListenAndServe())
}
