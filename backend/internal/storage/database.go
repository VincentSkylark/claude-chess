package storage

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the database connection
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", filepath)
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
			status TEXT DEFAULT 'active',
			turn TEXT DEFAULT 'white',
			result TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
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
			from_square TEXT NOT NULL,
			to_square TEXT NOT NULL,
			piece TEXT NOT NULL,
			captured TEXT,
			notation TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (game_id) REFERENCES games(id)
		)
	`)
	if err != nil {
		return err
	}

	// Positions table for position history
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS positions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			game_id TEXT NOT NULL,
			move_number INTEGER NOT NULL,
			fen TEXT NOT NULL,
			board_state TEXT NOT NULL,
			FOREIGN KEY (game_id) REFERENCES games(id)
		)
	`)

	return err
}

// SaveGame saves a game to the database
func SaveGame(db *sql.DB, gameID, mode string, difficulty int) error {
	_, err := db.Exec(`
		INSERT OR REPLACE INTO games (id, mode, difficulty, status)
		VALUES (?, ?, ?, 'active')
	`, gameID, mode, difficulty)
	return err
}

// SaveMove saves a move to the database
func SaveMove(db *sql.DB, gameID string, moveNumber int, from, to, piece, captured, notation string) error {
	_, err := db.Exec(`
		INSERT INTO moves (game_id, move_number, from_square, to_square, piece, captured, notation)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, gameID, moveNumber, from, to, piece, captured, notation)
	return err
}

// UpdateGameResult updates the game result
func UpdateGameResult(db *sql.DB, gameID, result string) error {
	_, err := db.Exec(`
		UPDATE games SET result = ?, status = 'completed', updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, result, gameID)
	return err
}

// GetGameMoves retrieves all moves for a game
func GetGameMoves(db *sql.DB, gameID string) ([]map[string]interface{}, error) {
	rows, err := db.Query(`
		SELECT move_number, from_square, to_square, piece, captured, notation
		FROM moves WHERE game_id = ? ORDER BY move_number
	`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var moves []map[string]interface{}
	for rows.Next() {
		var moveNumber int
		var from, to, piece, notation string
		var captured sql.NullString

		err := rows.Scan(&moveNumber, &from, &to, &piece, &captured, &notation)
		if err != nil {
			return nil, err
		}

		move := map[string]interface{}{
			"moveNumber": moveNumber,
			"from":       from,
			"to":         to,
			"piece":      piece,
			"notation":   notation,
		}
		if captured.Valid {
			move["captured"] = captured.String
		}

		moves = append(moves, move)
	}

	return moves, nil
}
