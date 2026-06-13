package ws

import (
	"encoding/json"
	"log"
	"time"

	"potrero-online-backend/internal/game"
	"potrero-online-backend/pkg/physics2d"
)

const tickRate = 16 * time.Millisecond

type ClientMessage struct {
	client  *Client
	content []byte
}

type Room struct {
	ID         string
	clients    map[*Client]bool
	incoming   chan *ClientMessage
	register   chan *Client
	unregister chan *Client

	state *game.GameState
}

func NewRoom(id string) *Room {
	return &Room{
		ID:         id,
		incoming:   make(chan *ClientMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
		state:      game.NewGameState(),
	}
}

func (r *Room) Run() {
	ticker := time.NewTicker(tickRate)
	defer ticker.Stop()

	for {
		select {
		case client := <-r.register:
			r.clients[client] = true
			r.state.Players[client.ID] = &game.Player{
				ID:       client.ID,
				Position: physics2d.Vector2D{X: 400, Y: 250},
				Radius:   15,
			}
			log.Printf("[Sala: %s] Jugador %s pisó la cancha", r.ID, client.ID)

		case client := <-r.unregister:
			if _, ok := r.clients[client]; ok {
				delete(r.state.Players, client.ID)
				delete(r.clients, client)
				close(client.send)
				log.Printf("[Sala: %s] Jugador %s abandonó", r.ID, client.ID)
			}

		case clientMsg := <-r.incoming:
			var wsMsg WSMessage
			if err := json.Unmarshal(clientMsg.content, &wsMsg); err == nil {
				switch wsMsg.Type {

				case "input":
					inputBytes, _ := json.Marshal(wsMsg.Payload)
					var newInputs game.PlayerInput
					json.Unmarshal(inputBytes, &newInputs)

					if player, exists := r.state.Players[clientMsg.client.ID]; exists {
						player.Inputs = newInputs
					}

				case "chat":
					for client := range r.clients {
						select {
						case client.send <- clientMsg.content:
						default:
							close(client.send)
							delete(r.clients, client)
						}
					}
				}
			}

		case <-ticker.C:
			if len(r.clients) > 0 {
				r.state.Update()

				stateMsg := WSMessage{
					Type:    "gameState",
					Payload: r.state,
				}

				stateBytes, err := json.Marshal(stateMsg)
				if err == nil {
					for client := range r.clients {
						select {
						case client.send <- stateBytes:
						default:
							close(client.send)
							delete(r.clients, client)
						}
					}
				}
			}
		}
	}
}
