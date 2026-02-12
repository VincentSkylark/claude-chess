package storage

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

// InitDB initializes the database connection
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}

	// Create tables if they don't exist
	err = createTables(db)
	if err != nil {
		return nil, err
	}

	log.Println("Database initialized successfully")
	return db, nil
}

func createTables(db *sql.DB) error {
	// Games table
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS games (
			id TEXT PRIMARY KEY,
			mode TEXT NOT NULL,
			difficulty INTEGER,
			status TEXT NOT NULL DEFAULT 'ongoing',
			current_fen TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			ended_at DATETIME
		)
	`)
	if err != nil {
		return err
	}

	// Moves table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS moves (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			game_id TEXT NOT NULL,
			move_number INTEGER NOT NULL,
			notation TEXT NOT NULL,
			from_square TEXT NOT NULL,
			to_square TEXT NOT NULL,
			fen_before TEXT NOT NULL,
			fen_after TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (game_id) REFERENCES games(id)
		)
	`)
	if err != nil {
		return err
	}

	// Players table for multiplayer games
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS players (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			game_id TEXT NOT NULL,
			color TEXT NOT NULL,
			ip_address TEXT,
			is_ai BOOLEAN DEFAULT FALSE,
			FOREIGN KEY (game_id) REFERENCES games(id)
		)
	`)

	return err
}

// SaveGame saves a game to the database
func SaveGame(db *sql.DB, gameID, mode string, difficulty int, currentFEN string) error {
	_, err := db.Exec(`
		INSERT OR REPLACE INTO games (id, mode, difficulty, status, current_fen)
		VALUES (?, ?, ?, 'ongoing', ?)
	`, gameID, mode, difficulty, currentFEN)
	return err
}

// SaveMove saves a move to the database
func SaveMove(db *sql.DB, gameID string, moveNumber int, notation, from, to, fenBefore, fenAfter string) error {
	_, err := db.Exec(`
		INSERT INTO moves (game_id, move_number, notation, from_square, to_square, fen_before, fen_after)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, gameID, moveNumber, notation, from, to, fenBefore, fenAfter)
	return err
}

// UpdateGameStatus updates the game status and optionally sets ended_at
func UpdateGameStatus(db *sql.DB, gameID, status string, setEnded bool) error {
	var err error
	if setEnded {
		_, err = db.Exec(`
			UPDATE games SET status = ?, ended_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, status, gameID)
	} else {
		_, err = db.Exec(`
			UPDATE games SET status = ?
			WHERE id = ?
		`, status, gameID)
	}
	return err
}

// UpdateCurrentFEN updates the current FEN for a game
func UpdateCurrentFEN(db *sql.DB, gameID, fen string) error {
	_, err := db.Exec(`
		UPDATE games SET current_fen = ?
		WHERE id = ?
	`, fen, gameID)
	return err
}

// AddPlayer adds a player to a game
func AddPlayer(db *sql.DB, gameID, color, ipAddress string, isAI bool) error {
	_, err := db.Exec(`
		INSERT INTO players (game_id, color, ip_address, is_ai)
		VALUES (?, ?, ?, ?)
	`, gameID, color, ipAddress, isAI)
	return err
}

// GetGame retrieves a game by ID
func GetGame(db *sql.DB, gameID string) (map[string]interface{}, error) {
	var mode, status, currentFEN string
	var difficulty sql.NullInt64
	var createdAt sql.NullString
	var endedAt sql.NullString

	err := db.QueryRow(`
		SELECT mode, difficulty, status, current_fen, created_at, ended_at
		FROM games WHERE id = ?
	`, gameID).Scan(&mode, &difficulty, &status, &currentFEN, &createdAt, &endedAt)
	if err != nil {
		return nil, err
	}

	game := map[string]interface{}{
		"id":          gameID,
		"mode":        mode,
		"status":      status,
		"current_fen": currentFEN,
	}
	if difficulty.Valid {
		game["difficulty"] = difficulty.Int64
	}
	if createdAt.Valid {
		game["created_at"] = createdAt.String
	}
	if endedAt.Valid {
		game["ended_at"] = endedAt.String
	}

	return game, nil
}

// GetGameMoves retrieves all moves for a game
func GetGameMoves(db *sql.DB, gameID string) ([]map[string]interface{}, error) {
	rows, err := db.Query(`
		SELECT move_number, notation, from_square, to_square, fen_before, fen_after
		FROM moves WHERE game_id = ? ORDER BY move_number
	`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var moves []map[string]interface{}
	for rows.Next() {
		var moveNumber int
		var notation, from, to, fenBefore, fenAfter string

		err := rows.Scan(&moveNumber, &notation, &from, &to, &fenBefore, &fenAfter)
		if err != nil {
			return nil, err
		}

		move := map[string]interface{}{
			"moveNumber": moveNumber,
			"notation":   notation,
			"from":       from,
			"to":         to,
			"fenBefore":  fenBefore,
			"fenAfter":   fenAfter,
		}

		moves = append(moves, move)
	}

	return moves, nil
}

// GetPlayers retrieves all players for a game
func GetPlayers(db *sql.DB, gameID string) ([]map[string]interface{}, error) {
	rows, err := db.Query(`
		SELECT color, ip_address, is_ai
		FROM players WHERE game_id = ?
	`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []map[string]interface{}
	for rows.Next() {
		var color string
		var ipAddress sql.NullString
		var isAI bool

		err := rows.Scan(&color, &ipAddress, &isAI)
		if err != nil {
			return nil, err
		}

		player := map[string]interface{}{
			"color": color,
			"is_ai": isAI,
		}
		if ipAddress.Valid {
			player["ip_address"] = ipAddress.String
		}

		players = append(players, player)
	}

	return players, nil
}

// DeleteMovesFromMoveNumber deletes all moves from a specific move number onwards
// This is used for undo functionality to remove undone moves from the database
func DeleteMovesFromMoveNumber(db *sql.DB, gameID string, fromMoveNumber int) error {
	_, err := db.Exec(`
		DELETE FROM moves
		WHERE game_id = ? AND move_number >= ?
	`, gameID, fromMoveNumber)
	return err
}
