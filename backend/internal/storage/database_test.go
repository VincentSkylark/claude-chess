package storage

import (
	"os"
	"testing"
)

func TestInitDB(t *testing.T) {
	// Create a temporary database file
	tmpFile := "test_chess.db"
	defer os.Remove(tmpFile)

	// Initialize database
	db, err := InitDB(tmpFile)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Verify games table exists
	var name string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='games'").Scan(&name)
	if err != nil {
		t.Fatalf("games table not found: %v", err)
	}
	if name != "games" {
		t.Fatalf("Expected table name 'games', got '%s'", name)
	}

	// Verify moves table exists
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='moves'").Scan(&name)
	if err != nil {
		t.Fatalf("moves table not found: %v", err)
	}
	if name != "moves" {
		t.Fatalf("Expected table name 'moves', got '%s'", name)
	}

	// Verify players table exists
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='players'").Scan(&name)
	if err != nil {
		t.Fatalf("players table not found: %v", err)
	}
	if name != "players" {
		t.Fatalf("Expected table name 'players', got '%s'", name)
	}
}

func TestSaveAndGetGame(t *testing.T) {
	tmpFile := "test_game.db"
	defer os.Remove(tmpFile)

	db, err := InitDB(tmpFile)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Save a game
	err = SaveGame(db, "test-game-1", "ai", 2, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatalf("Failed to save game: %v", err)
	}

	// Get the game
	game, err := GetGame(db, "test-game-1")
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}

	if game["id"] != "test-game-1" {
		t.Errorf("Expected id 'test-game-1', got '%v'", game["id"])
	}
	if game["mode"] != "ai" {
		t.Errorf("Expected mode 'ai', got '%v'", game["mode"])
	}
	if game["status"] != "ongoing" {
		t.Errorf("Expected status 'ongoing', got '%v'", game["status"])
	}
	if game["difficulty"].(int64) != 2 {
		t.Errorf("Expected difficulty 2, got '%v'", game["difficulty"])
	}
}

func TestSaveAndGetMoves(t *testing.T) {
	tmpFile := "test_moves.db"
	defer os.Remove(tmpFile)

	db, err := InitDB(tmpFile)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Save a game first
	err = SaveGame(db, "test-game-2", "ai", 1, "start-fen")
	if err != nil {
		t.Fatalf("Failed to save game: %v", err)
	}

	// Save a move
	err = SaveMove(db, "test-game-2", 1, "e2e4", "e2", "e4", "fen-before", "fen-after")
	if err != nil {
		t.Fatalf("Failed to save move: %v", err)
	}

	// Get moves
	moves, err := GetGameMoves(db, "test-game-2")
	if err != nil {
		t.Fatalf("Failed to get moves: %v", err)
	}

	if len(moves) != 1 {
		t.Fatalf("Expected 1 move, got %d", len(moves))
	}

	if moves[0]["notation"] != "e2e4" {
		t.Errorf("Expected notation 'e2e4', got '%v'", moves[0]["notation"])
	}
	if moves[0]["from"] != "e2" {
		t.Errorf("Expected from 'e2', got '%v'", moves[0]["from"])
	}
	if moves[0]["to"] != "e4" {
		t.Errorf("Expected to 'e4', got '%v'", moves[0]["to"])
	}
}

func TestAddAndGetPlayers(t *testing.T) {
	tmpFile := "test_players.db"
	defer os.Remove(tmpFile)

	db, err := InitDB(tmpFile)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Save a game first
	err = SaveGame(db, "test-game-3", "multiplayer", 0, "start-fen")
	if err != nil {
		t.Fatalf("Failed to save game: %v", err)
	}

	// Add players
	err = AddPlayer(db, "test-game-3", "white", "192.168.1.1", false)
	if err != nil {
		t.Fatalf("Failed to add white player: %v", err)
	}

	err = AddPlayer(db, "test-game-3", "black", "", true)
	if err != nil {
		t.Fatalf("Failed to add black player (AI): %v", err)
	}

	// Get players
	players, err := GetPlayers(db, "test-game-3")
	if err != nil {
		t.Fatalf("Failed to get players: %v", err)
	}

	if len(players) != 2 {
		t.Fatalf("Expected 2 players, got %d", len(players))
	}

	// Find white player
	var whitePlayer map[string]interface{}
	for _, p := range players {
		if p["color"] == "white" {
			whitePlayer = p
			break
		}
	}

	if whitePlayer == nil {
		t.Fatal("White player not found")
	}
	if whitePlayer["ip_address"] != "192.168.1.1" {
		t.Errorf("Expected IP '192.168.1.1', got '%v'", whitePlayer["ip_address"])
	}
	if whitePlayer["is_ai"] != false {
		t.Errorf("Expected is_ai false, got '%v'", whitePlayer["is_ai"])
	}
}

func TestUpdateGameStatus(t *testing.T) {
	tmpFile := "test_status.db"
	defer os.Remove(tmpFile)

	db, err := InitDB(tmpFile)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Save a game
	err = SaveGame(db, "test-game-4", "ai", 1, "start-fen")
	if err != nil {
		t.Fatalf("Failed to save game: %v", err)
	}

	// Update status to checkmate
	err = UpdateGameStatus(db, "test-game-4", "checkmate", true)
	if err != nil {
		t.Fatalf("Failed to update game status: %v", err)
	}

	// Verify status
	game, err := GetGame(db, "test-game-4")
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}

	if game["status"] != "checkmate" {
		t.Errorf("Expected status 'checkmate', got '%v'", game["status"])
	}

	// Verify ended_at is set
	if game["ended_at"] == nil {
		t.Error("Expected ended_at to be set")
	}
}
