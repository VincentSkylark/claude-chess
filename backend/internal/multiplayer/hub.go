package multiplayer

import (
	"log"
)

// Hub maintains the set of active games and broadcasts messages
type Hub struct {
	games     map[string]*Game
	broadcast chan *Message
	register  chan *Client
	unregister chan *Client
}

// Game represents a multiplayer game room
type Game struct {
	ID      string
	Clients map[*Client]bool
	Host    *Client
}

// Message represents a message to be broadcast
type Message struct {
	GameID string
	Data   []byte
}

// NewHub creates a new Hub
func NewHub() *Hub {
	return &Hub{
		games:     make(map[string]*Game),
		broadcast: make(chan *Message),
		register:  make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	game, ok := h.games[client.GameID]
	if !ok {
		// Create new game, this client is the host
		game = &Game{
			ID:      client.GameID,
			Clients: make(map[*Client]bool),
			Host:    client,
		}
		h.games[client.GameID] = game
		log.Printf("Created new game: %s", client.GameID)
	}

	game.Clients[client] = true

	// Notify other players
	if len(game.Clients) == 2 {
		// Game can start
		for c := range game.Clients {
			c.Send <- []byte(`{"type":"game_start","payload":{"color":"` + getPlayerColor(c, game) + `"}}`)
		}
	}
}

func (h *Hub) unregisterClient(client *Client) {
	game, ok := h.games[client.GameID]
	if !ok {
		return
	}

	if _, ok := game.Clients[client]; ok {
		delete(game.Clients, client)
		close(client.Send)

		// Notify other players about disconnection
		for c := range game.Clients {
			c.Send <- []byte(`{"type":"disconnect","payload":{"message":"Opponent disconnected"}}`)
		}

		// Remove game if empty
		if len(game.Clients) == 0 {
			delete(h.games, client.GameID)
		}
	}
}

func (h *Hub) broadcastMessage(message *Message) {
	game, ok := h.games[message.GameID]
	if !ok {
		return
	}

	for client := range game.Clients {
		select {
		case client.Send <- message.Data:
		default:
			close(client.Send)
			delete(game.Clients, client)
		}
	}
}

func getPlayerColor(client *Client, game *Game) string {
	if client == game.Host {
		return "white"
	}
	return "black"
}
