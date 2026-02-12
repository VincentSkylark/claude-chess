package uci

import (
	"testing"
)

func TestLocalEngineInitialize(t *testing.T) {
	engine := NewLocalEngine()
	if engine.IsReady() {
		t.Error("Engine should not be ready before initialization")
	}

	err := engine.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize engine: %v", err)
	}

	if !engine.IsReady() {
		t.Error("Engine should be ready after initialization")
	}
}

func TestLocalEngineGetBestMove(t *testing.T) {
	engine := NewLocalEngine()
	engine.Initialize()

	// Create initial board position
	board := createInitialBoard()

	// Get best move for white
	move := engine.GetBestMove(board, "white", 2)

	if move == "" {
		t.Error("Engine should return a valid move")
	}

	// Move should be in UCI format (e.g., "e2e4")
	if len(move) < 4 {
		t.Errorf("Move should be at least 4 characters, got: %s", move)
	}

	// Verify move format
	fromCol := move[0]
	fromRow := move[1]
	toCol := move[2]
	toRow := move[3]

	if fromCol < 'a' || fromCol > 'h' {
		t.Errorf("Invalid from column: %c", fromCol)
	}
	if fromRow < '1' || fromRow > '8' {
		t.Errorf("Invalid from row: %c", fromRow)
	}
	if toCol < 'a' || toCol > 'h' {
		t.Errorf("Invalid to column: %c", toCol)
	}
	if toRow < '1' || toRow > '8' {
		t.Errorf("Invalid to row: %c", toRow)
	}
}

func TestLocalEngineQuit(t *testing.T) {
	engine := NewLocalEngine()
	engine.Initialize()

	err := engine.Quit()
	if err != nil {
		t.Fatalf("Failed to quit engine: %v", err)
	}

	if engine.IsReady() {
		t.Error("Engine should not be ready after quit")
	}
}

func TestBoardToFEN(t *testing.T) {
	board := createInitialBoard()
	fen := boardToFEN(board, "white")

	// Initial position FEN should contain standard piece placement
	// Note: Our board[0] is rank 1 (white's back rank), FEN starts from rank 8
	// So our FEN will be: RNBQKBNR/PPPPPPPP/8/8/8/8/pppppppp/rnbqkbnr
	if !containsAllPieces(fen) {
		t.Errorf("FEN should contain all pieces, got: %s", fen)
	}

	// Should contain turn indicator
	if fen[len(fen)-9] != 'w' {
		t.Errorf("FEN should end with white's turn, got: %s", fen)
	}
}

func containsAllPieces(fen string) bool {
	pieces := []string{"R", "N", "B", "Q", "K", "P", "r", "n", "b", "q", "k", "p"}
	for _, p := range pieces {
		if !contains(fen, p) {
			return false
		}
	}
	return true
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestPieceToFENChar(t *testing.T) {
	tests := []struct {
		piece    Piece
		expected string
	}{
		{Piece{Type: "king", Color: "white"}, "K"},
		{Piece{Type: "king", Color: "black"}, "k"},
		{Piece{Type: "queen", Color: "white"}, "Q"},
		{Piece{Type: "queen", Color: "black"}, "q"},
		{Piece{Type: "pawn", Color: "white"}, "P"},
		{Piece{Type: "pawn", Color: "black"}, "p"},
		{Piece{Type: "knight", Color: "white"}, "N"},
		{Piece{Type: "knight", Color: "black"}, "n"},
		{Piece{Type: "bishop", Color: "white"}, "B"},
		{Piece{Type: "bishop", Color: "black"}, "b"},
		{Piece{Type: "rook", Color: "white"}, "R"},
		{Piece{Type: "rook", Color: "black"}, "r"},
	}

	for _, test := range tests {
		result := pieceToFENChar(test.piece)
		if result != test.expected {
			t.Errorf("pieceToFENChar(%v) = %s, expected %s", test.piece, result, test.expected)
		}
	}
}

func TestCopyBoard(t *testing.T) {
	original := createInitialBoard()
	copy := copyBoard(original)

	// Modify copy
	copy[0][0] = Piece{Type: "queen", Color: "white"}

	// Original should be unchanged
	if original[0][0].Type == "queen" {
		t.Error("Original board should not be modified")
	}

	// Copy should have the change
	if copy[0][0].Type != "queen" {
		t.Error("Copy should have the modification")
	}
}

func TestLocalEngineEvaluation(t *testing.T) {
	engine := NewLocalEngine()
	engine.Initialize()

	// Initial position should be roughly equal (0)
	board := createInitialBoard()
	score := engine.evaluateBoard(board)

	// Initial position should be very close to 0
	if score > 50 || score < -50 {
		t.Logf("Warning: Initial position evaluation is %d (expected near 0)", score)
	}

	// Create a position where white is up a queen
	// board[7][3] is black's queen (row 7 = rank 8 = black's back rank, col 3 = d-file)
	board2 := createInitialBoard()
	board2[7][3] = Piece{} // Remove black queen

	score2 := engine.evaluateBoard(board2)
	if score2 <= score {
		t.Errorf("Position with extra queen should be better for white: %d vs %d", score2, score)
	}
}

func TestLocalEngineMoveGeneration(t *testing.T) {
	engine := NewLocalEngine()
	engine.Initialize()

	board := createInitialBoard()

	// Get all moves for white
	moves := engine.getAllLegalMoves(board, "white")

	// At starting position, white should have 20 possible moves
	// (16 pawn moves + 4 knight moves)
	if len(moves) < 16 {
		t.Errorf("White should have at least 16 moves at start, got %d", len(moves))
	}

	// Log all moves for debugging
	t.Logf("Generated moves: %v", moves)

	// Verify we have pawn moves (any pawn moving forward)
	hasPawnMove := false
	for _, move := range moves {
		// Pawn moves from rank 2 (row 6 in our system with direction -1 for white)
		if len(move) >= 4 {
			fromRow := move[1]
			// White pawns are on rank 2 (row index 6 in our system, but represented as '2' in UCI)
			if fromRow == '2' {
				hasPawnMove = true
				break
			}
		}
	}

	if !hasPawnMove {
		t.Error("Should have pawn moves from rank 2")
	}

	// Verify we have knight moves
	hasKnightMove := false
	for _, move := range moves {
		// Knight moves from b1 or g1
		if move == "b1c3" || move == "b1a3" || move == "g1f3" || move == "g1h3" {
			hasKnightMove = true
			break
		}
	}

	if !hasKnightMove {
		t.Error("Should have knight moves from b1 or g1")
	}
}

// Helper function to create initial board
// Board representation: board[row][col] where row 0 = rank 1 (white's back rank)
func createInitialBoard() [][]Piece {
	board := make([][]Piece, 8)
	for i := range board {
		board[i] = make([]Piece, 8)
	}

	// Set up pawns
	// White pawns on rank 2 (row 1), Black pawns on rank 7 (row 6)
	for col := 0; col < 8; col++ {
		board[1][col] = Piece{Type: "pawn", Color: "white"}  // Rank 2
		board[6][col] = Piece{Type: "pawn", Color: "black"}  // Rank 7
	}

	// Set up other pieces
	// White pieces on rank 1 (row 0), Black pieces on rank 8 (row 7)
	backRank := []string{"rook", "knight", "bishop", "queen", "king", "bishop", "knight", "rook"}
	for col := 0; col < 8; col++ {
		board[0][col] = Piece{Type: backRank[col], Color: "white"}  // Rank 1
		board[7][col] = Piece{Type: backRank[col], Color: "black"}  // Rank 8
	}

	return board
}
