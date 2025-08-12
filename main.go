// Package main
package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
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

	if err != nil {
		log.Println(err)
		return
	}

	defer conn.Close()

	for {
		messageType, content, err := conn.ReadMessage()
		if err != nil {
			log.Println(err)
			return
		}

		if err := conn.WriteMessage(messageType, content); err != nil {
			log.Println(err)
			return
		}

	}

}

func main() {

	router := http.NewServeMux()
	router.HandleFunc("/ws", WebSocketHandler)

	server := http.Server{
		Addr:    ":6969",
		Handler: router,
	}

	log.Fatal(server.ListenAndServe())
}
