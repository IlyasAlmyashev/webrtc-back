package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Message struct {
	Type string `json:"type"`
	Room string `json:"room"`
	Data string `json:"data"`
}

var rooms = make(map[string][]*websocket.Conn)

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	var currentRoom string

	for {
		var msg Message
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}

		if msg.Type == "join" {
			currentRoom = msg.Room
			rooms[currentRoom] = append(rooms[currentRoom], conn)
			continue
		}

		// relay to others in room
		for _, c := range rooms[currentRoom] {
			if c != conn {
				c.WriteJSON(msg)
			}
		}
	}
}

func main() {
	http.HandleFunc("/ws", wsHandler)

	log.Println("Signaling server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
