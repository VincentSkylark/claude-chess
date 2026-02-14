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
	Mode        string `json:"mode"`        // "ai" or "multiplayer"
	Difficulty  int    `json:"difficulty"`  // 1, 2, or 3 for AI mode
	PlayerIP    string `json:"playerIp"`    // For multiplayer
	PlayerSide  string `json:"playerSide"`  // "white" or "black" - the side the human player controls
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

	// Validate and default playerSide
	if req.PlayerSide != "" && req.PlayerSide != "white" && req.PlayerSide != "black" {
		http.Error(w, "Invalid playerSide. Must be 'white' or 'black'", http.StatusBadRequest)
		return
	}
	if req.PlayerSide == "" {
		req.PlayerSide = "white"
	}

	gameID := m.engine.NewGame(req.Mode, req.Difficulty, req.PlayerSide)

	// Save to database
	initialFEN := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	err := storage.SaveGame(m.db, gameID, req.Mode, req.Difficulty, initialFEN)
	if err != nil {
		log.Printf("Error saving game to database: %v", err)
		http.Error(w, "Failed to create game", http.StatusInternalServerError)
		return
	}

	// Add players - player is on their chosen side, AI is on the opposite side
	if req.Mode == "ai" {
		storage.AddPlayer(m.db, gameID, req.PlayerSide, "", false)
		// AI plays the opposite side
		aiSide := "black"
		if req.PlayerSide == "black" {
			aiSide = "white"
		}
		storage.AddPlayer(m.db, gameID, aiSide, "", true)
	}

	// If player picked black in AI mode, AI (white) moves first
	var aiMove *engine.Move
	if req.Mode == "ai" && req.PlayerSide == "black" {
		aiMove = m.engine.MakeInitialAIMove(gameID)
	}

	response := map[string]interface{}{
		"gameId":     gameID,
		"board":      m.engine.GetBoard(gameID),
		"turn":       "white",
		"mode":       req.Mode,
		"playerSide": req.PlayerSide,
	}

	if req.Mode == "ai" {
		response["difficulty"] = req.Difficulty
	}

	// Include AI move if it was made
	if aiMove != nil {
		response["aiMove"] = aiMove
		state := m.engine.GetGameState(gameID)
		if state != nil {
			response["board"] = state.Board
			response["turn"] = state.Turn
			response["moveHistory"] = state.MoveHistory
		}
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

	// Save player's move to database
	if result.PlayerMove != nil {
		// Move numbers are 1-indexed
		moveNumber := len(result.MoveHistory)
		if result.AIMove != nil {
			// If AI also moved, player move is the second-to-last
			moveNumber = len(result.MoveHistory) - 1
		}
		err := storage.SaveMove(m.db, gameID, moveNumber, result.PlayerMove.Notation,
			result.PlayerMove.From, result.PlayerMove.To,
			result.FENBeforeMove, result.FENAfterPlayerMove)
		if err != nil {
			log.Printf("Error saving player move to database: %v", err)
		}
	}

	// Save AI's move to database (if AI moved)
	if result.AIMove != nil {
		// Move numbers are 1-indexed, AI move is always the last one
		moveNumber := len(result.MoveHistory)
		err := storage.SaveMove(m.db, gameID, moveNumber, result.AIMove.Notation,
			result.AIMove.From, result.AIMove.To,
			result.FENAfterPlayerMove, result.FENAfterMove)
		if err != nil {
			log.Printf("Error saving AI move to database: %v", err)
		}
	}

	// Update current FEN in games table
	storage.UpdateCurrentFEN(m.db, gameID, result.FENAfterMove)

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

// UndoMove undoes the last move(s)
// In AI mode, undoes both player and AI moves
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

	// Delete undone moves from database
	// Move numbers are 1-indexed, so after undoing, we keep moves 1 to newHistoryLen
	newHistoryLen := len(result.MoveHistory)
	err = storage.DeleteMovesFromMoveNumber(m.db, gameID, newHistoryLen+1)
	if err != nil {
		log.Printf("Error deleting moves from database: %v", err)
	}

	// Update current FEN in database
	if result.CurrentFEN != "" {
		storage.UpdateCurrentFEN(m.db, gameID, result.CurrentFEN)
	}

	// Reset game status if it was checkmate/stalemate/draw (undo allows continuing)
	state := m.engine.GetGameState(gameID)
	if state != nil && (state.IsCheckmate || state.IsStalemate || state.IsDraw) {
		// Game status in engine should be updated by rebuildGameState
		// But double-check database is synced
		storage.UpdateGameStatus(m.db, gameID, "ongoing", false)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
