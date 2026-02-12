package game

import (
	"encoding/json"
	"net/http"

	"chess-game/internal/engine"
)

// Manager handles game state and operations
type Manager struct {
	engine *engine.Engine
}

// NewManager creates a new game manager
func NewManager() *Manager {
	return &Manager{
		engine: engine.NewEngine(),
	}
}

// GameRequest represents a request to create or modify a game
type GameRequest struct {
	Mode       string `json:"mode"`       // "ai" or "multiplayer"
	Difficulty int    `json:"difficulty"` // 1, 2, or 3 for AI mode
	PlayerIP   string `json:"playerIp"`   // For multiplayer
}

// MoveRequest represents a move request
type MoveRequest struct {
	From      string `json:"from"`      // e.g., "e2"
	To        string `json:"to"`        // e.g., "e4"
	Promotion string `json:"promotion"` // "q", "r", "b", "n" or empty
}

// NewGame creates a new game
func (m *Manager) NewGame(w http.ResponseWriter, r *http.Request) {
	var req GameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	gameID := m.engine.NewGame(req.Mode, req.Difficulty)

	response := map[string]interface{}{
		"gameId": gameID,
		"board":  m.engine.GetBoard(gameID),
		"turn":   "white",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetGame retrieves the current game state
func (m *Manager) GetGame(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}

	state := m.engine.GetGameState(gameID)
	if state == nil {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(state)
}

// MakeMove makes a move in the game
func (m *Manager) MakeMove(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}

	var req MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := m.engine.MakeMove(gameID, req.From, req.To, req.Promotion)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// UndoMove undoes the last move
func (m *Manager) UndoMove(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}

	result, err := m.engine.UndoMove(gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
