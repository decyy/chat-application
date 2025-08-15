// Package models
package models

type User struct {
	ID       int
	Username string
	Password string
}

type Messages struct {
	ID      int
	Content string

	User   *User
	UserID int

	Room   *Room
	RoomID int
}

type Room struct {
	ID       int
	Name     string
	JoinCode int
}

type RoomList struct {
	User   *User
	UserID int

	Room   *Room
	RoomID int
}
