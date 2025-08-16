// Package network
package network

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/decyy/chatapplication/models"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	Upgrader websocket.Upgrader
	Database *sql.DB
}

func ParseJSONData(content []byte) models.Message {
	message := models.Message{}
	err := json.Unmarshal(content, &message)
	if err != nil {
		log.Println(err)
	}

	return message
}

func (ws WebSocketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	conn, err := ws.Upgrader.Upgrade(w, r, nil)
	errHandler(err)

	defer conn.Close()

	for {
		messageType, content, err := conn.ReadMessage()
		errHandler(err)

		contentData := ParseJSONData(content)
		userMessage := models.Message{
			Content: contentData.Content,
			User: models.User{
				ID: contentData.User.HandleUser(ws.Database),
			},
			Room: models.Room{
				Name: contentData.Room.HandleRoom(ws.Database),
			},
		}

		userMessage.InsertMessageIntoDB(ws.Database)

		if err := conn.WriteMessage(messageType, content); err != nil {
			log.Println(err)
		}
	}
}

func errHandler(err error) {
	if err != nil {
		log.Println(err)
	}
}
