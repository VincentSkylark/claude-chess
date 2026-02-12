package game

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"chess-game/internal/engine"
	"chess-game/internal/storage"
	"github.com/gorilla/mux"
)

// Manager handles game state and operations
type Manager struct {
	engine *engine.Engine
	db     *sql.DB
	mu     sync.RWMutex
}

// NewManager creates a new game manager
func NewManager(db *sql.DB) *Manager {
	return &Manager{
		engine: engine.NewEngine(),
		db:     db,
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
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Mode != "ai" && req.Mode != "multiplayer" {
		http.Error(w, "Invalid game mode. Must be 'ai' or 'multiplayer'", http.StatusBadRequest)
		return
	}

	if req.Mode == "ai" && (req.Difficulty < 1 || req.Difficulty > 3) {
		http.Error(w, "Invalid difficulty. Must be 1, 2, or 3", http.StatusBadRequest)
		return
	}

	gameID := m.engine.NewGame(req.Mode, req.Difficulty)

	// Save to database
	initialFEN := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	err := storage.SaveGame(m.db, gameID, req.Mode, req.Difficulty, initialFEN)
	if err != nil {
		log.Printf("Error saving game to database: %v", err)
		http.Error(w, "Failed to create game", http.StatusInternalServerError)
		return
	}

	// Add players
	if req.Mode == "ai" {
		storage.AddPlayer(m.db, gameID, "white", "", false)
		storage.AddPlayer(m.db, gameID, "black", "", true)
	}

	response := map[string]interface{}{
		"gameId": gameID,
		"board":  m.engine.GetBoard(gameID),
		"turn":   "white",
		"mode":   req.Mode,
	}

	if req.Mode == "ai" {
		response["difficulty"] = req.Difficulty
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// GetGame retrieves the current game state
func (m *Manager) GetGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	gameID := vars["id"]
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
	vars := mux.Vars(r)
	gameID := vars["id"]
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}

	var req MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate move format
	if len(req.From) != 2 || len(req.To) != 2 {
		http.Error(w, "Invalid move format. Use algebraic notation (e.g., e2e4)", http.StatusBadRequest)
		return
	}

	result, err := m.engine.MakeMove(gameID, req.From, req.To, req.Promotion)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Save move to database
	state := m.engine.GetGameState(gameID)
	if state != nil && len(state.MoveHistory) > 0 {
		lastMove := state.MoveHistory[len(state.MoveHistory)-1]
		moveNumber := len(state.MoveHistory)

		// Use FEN from the move result for accurate tracking
		fenBefore := result.FENBeforeMove
		fenAfter := result.FENAfterMove

		err := storage.SaveMove(m.db, gameID, moveNumber, lastMove.Notation, lastMove.From, lastMove.To, fenBefore, fenAfter)
		if err != nil {
			log.Printf("Error saving move to database: %v", err)
		}

		// Update current FEN in games table
		storage.UpdateCurrentFEN(m.db, gameID, fenAfter)
	}

	// Check for game end conditions
	if result.IsCheckmate {
		storage.UpdateGameStatus(m.db, gameID, "checkmate", true)
	} else if result.IsStalemate {
		storage.UpdateGameStatus(m.db, gameID, "stalemate", true)
	} else if result.IsDraw {
		storage.UpdateGameStatus(m.db, gameID, "draw", true)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// UndoMove undoes the last move
func (m *Manager) UndoMove(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	gameID := vars["id"]
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}

	result, err := m.engine.UndoMove(gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Update FEN after undo
	state := m.engine.GetGameState(gameID)
	if state != nil {
		fenAfter := BoardToFEN(state)
		storage.UpdateCurrentFEN(m.db, gameID, fenAfter)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
