// Package network
package network

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/decyy/chatapplication/models"
	"github.com/gorilla/websocket"
)

func ParseJSONData(content []byte) models.Message {
	message := models.Message{}
	err := json.Unmarshal(content, &message)
	if err != nil {
		log.Println(err)
	}

	return message
}

type WebSocketHandler struct {
	Server   *Server
	Upgrader websocket.Upgrader
	Database *sql.DB
}

type Client struct {
	conn *websocket.Conn
	User models.User
	Room models.Room
}

type Server struct {
	connections map[*Client]bool
}

func NewServer() *Server {
	return &Server{
		connections: make(map[*Client]bool),
	}
}

func (wsh WebSocketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	conn, err := wsh.Upgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Println("Failed Upgrading: ", err)
	}

	client := Client{
		conn: conn,
		Room: models.Room{Name: "1"},
	}
	wsh.Server.connections[&client] = true

	defer func() {
		delete(wsh.Server.connections, &client)
		conn.Close()
	}()

	fmt.Printf("Connected devices: %v", len(wsh.Server.connections))

	for {
		_, content, err := conn.ReadMessage()
		if err != nil {
			log.Println("Failed reading message: ", err)
			break
		}

		contentData := ParseJSONData(content)

		userMessage := models.Message{
			Content: contentData.Content,
			User: models.User{
				ID:       contentData.User.HandleUser(wsh.Database),
				Username: contentData.User.Username,
			},
			Room: models.Room{
				Name:     contentData.Room.Name,
				JoinCode: contentData.Room.HandleRoom(wsh.Database),
			},
		}

		client.User = userMessage.User
		client.Room = userMessage.Room

		wsh.Server.connections[&client] = true

		message := fmt.Sprintf("%s: %s", userMessage.User.Username, userMessage.Content)

		userMessage.InsertMessageIntoDB(wsh.Database)
		wsh.Server.broadcast(client, message)

	}
}

func (server *Server) broadcast(client Client, message string) {
	for connectedClients := range server.connections {
		if client.Room.Name == connectedClients.Room.Name {
			if err := connectedClients.conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
				fmt.Println("Error broadcasting message: ", err)
			}
		} else {
			continue
		}
	}
}
