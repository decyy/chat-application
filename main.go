// Package main
package main

import (
	"html/template"
	"log"
	"net/http"
)

type Message struct {
	ID      int
	UserID  string
	Content string
	// RoomID  int
}

type MessageList []Message

var tmpl *template.Template

func init() {
	tmpl = template.Must(template.ParseGlob("./website/*.gohtml"))
}

func main() {

	router := http.NewServeMux()
	messageList := MessageList{}

	router.HandleFunc("/msg", func(w http.ResponseWriter, r *http.Request) {
		amountMessages := struct{ Amount int }{Amount: len(messageList)}
		tmpl.ExecuteTemplate(w, "main.gohtml", amountMessages)
	})

	router.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		tmpl.ExecuteTemplate(w, "messages.gohtml", messageList)
	})

	router.HandleFunc("POST /msg/create", func(w http.ResponseWriter, r *http.Request) {
		name := r.FormValue("name")
		message := r.FormValue("message")

		userMessage := Message{ID: 1, UserID: name, Content: message}
		messageList = append(messageList, userMessage)

		tmpl.ExecuteTemplate(w, "messages.gohtml", messageList)
	})

	server := http.Server{
		Addr:    ":10101",
		Handler: router,
	}

	log.Fatal(server.ListenAndServe())
}
