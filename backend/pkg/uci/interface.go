package uci

// Interface defines the UCI protocol interface for chess engines
type Interface interface {
	// Initialize prepares the engine for use
	Initialize() error

	// GetBestMove returns the best move for the given position
	GetBestMove(board [][]Piece, turn string, depth int) string

	// SetOption sets a UCI option
	SetOption(name, value string) error

	// Quit shuts down the engine
	Quit() error
}

// Piece represents a chess piece for UCI
type Piece struct {
	Type  string
	Color string
}

// LocalEngine is a simple local chess engine implementation
type LocalEngine struct {
	initialized bool
}

// NewLocalEngine creates a new local engine
func NewLocalEngine() *LocalEngine {
	return &LocalEngine{}
}

// Initialize prepares the engine
func (e *LocalEngine) Initialize() error {
	e.initialized = true
	return nil
}

// GetBestMove returns the best move (simple implementation)
func (e *LocalEngine) GetBestMove(board [][]Piece, turn string, depth int) string {
	// This is a placeholder implementation
	// A real implementation would use minimax with alpha-beta pruning
	// For now, just find the first legal move
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Type != "" && piece.Color == turn {
				// Try to find a move
				moves := e.getLegalMoves(board, row, col, turn)
				if len(moves) > 0 {
					return moves[0]
				}
			}
		}
	}
	return ""
}

// SetOption sets a UCI option (placeholder)
func (e *LocalEngine) SetOption(name, value string) error {
	return nil
}

// Quit shuts down the engine
func (e *LocalEngine) Quit() error {
	e.initialized = false
	return nil
}

func (e *LocalEngine) getLegalMoves(board [][]Piece, row, col int, turn string) []string {
	moves := []string{}
	piece := board[row][col]

	// Simplified move generation
	switch piece.Type {
	case "pawn":
		direction := 1
		if turn == "white" {
			direction = -1
		}
		// Forward move
		newRow := row + direction
		if newRow >= 0 && newRow < 8 && board[newRow][col].Type == "" {
			moves = append(moves, e.toUCI(row, col, newRow, col))
		}
	case "knight":
		knightMoves := [][2]int{{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2}, {1, -2}, {1, 2}, {2, -1}, {2, 1}}
		for _, m := range knightMoves {
			newRow, newCol := row+m[0], col+m[1]
			if newRow >= 0 && newRow < 8 && newCol >= 0 && newCol < 8 {
				if board[newRow][newCol].Type == "" || board[newRow][newCol].Color != turn {
					moves = append(moves, e.toUCI(row, col, newRow, newCol))
				}
			}
		}
	case "bishop", "rook", "queen", "king":
		// Simplified: just try adjacent squares
		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				if dr == 0 && dc == 0 {
					continue
				}
				newRow, newCol := row+dr, col+dc
				if newRow >= 0 && newRow < 8 && newCol >= 0 && newCol < 8 {
					if board[newRow][newCol].Type == "" || board[newRow][newCol].Color != turn {
						moves = append(moves, e.toUCI(row, col, newRow, newCol))
					}
				}
			}
		}
	}

	return moves
}

func (e *LocalEngine) toUCI(fromRow, fromCol, toRow, toCol int) string {
	from := string(rune('a'+fromCol)) + string(rune('1'+fromRow))
	to := string(rune('a'+toCol)) + string(rune('1'+toRow))
	return from + to
}
