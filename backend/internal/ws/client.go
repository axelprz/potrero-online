package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	ID   string
	room *Room
	conn *websocket.Conn
	send chan []byte
}

func (c *Client) readPump() {
	defer func() {
		c.room.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Error leyendo WS: %v", err)
			}
			break
		}

		c.room.incoming <- &ClientMessage{
			client:  c,
			content: message,
		}
	}
}

func (c *Client) writePump() {
	defer func() {
		c.conn.Close()
	}()

	for message := range c.send {
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			return
		}
	}
	c.conn.WriteMessage(websocket.CloseMessage, []byte{})
}

func ServeWs(manager *RoomManager, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error de upgrade:", err)
		return
	}

	roomID := r.URL.Query().Get("room")
	if roomID == "" {
		roomID = "lobby"
	}

	room := manager.GetRoom(roomID)
	if room == nil {
		log.Printf("[Sistema] Creando nueva sala: %s", roomID)
		room = manager.CreateRoom(roomID)
	}

	clientID := uuid.New().String()

	client := &Client{
		ID:   clientID,
		room: room,
		conn: conn,
		send: make(chan []byte, 256),
	}

	client.room.register <- client
	welcomeMsg := WSMessage{
		Type:    "welcome",
		Payload: clientID,
	}
	welcomeBytes, _ := json.Marshal(welcomeMsg)
	client.conn.WriteMessage(websocket.TextMessage, welcomeBytes)

	go client.writePump()
	go client.readPump()
}
