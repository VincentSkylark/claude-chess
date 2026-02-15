package engine

import (
	"fmt"
	"strings"
	"sync"

	"chess-game/pkg/uci"
)

// Engine represents the chess engine
type Engine struct {
	games  map[string]*GameState
	mu     sync.RWMutex
	uci    uci.Interface
}

// GameState represents the state of a chess game
type GameState struct {
	ID           string       `json:"id"`
	Mode         string       `json:"mode"`
	Difficulty   int          `json:"difficulty"`
	PlayerSide   string       `json:"playerSide"`   // "white" or "black" - the side the human player controls
	Board        [][]Piece    `json:"board"`
	Turn         string       `json:"turn"`
	MoveHistory  []Move       `json:"moveHistory"`
	Captured     Captured     `json:"captured"`
	IsCheck      bool         `json:"isCheck"`
	IsCheckmate  bool         `json:"isCheckmate"`
	IsStalemate  bool         `json:"isStalemate"`
	IsDraw       bool         `json:"isDraw"`
	Winner       string       `json:"winner,omitempty"`
	// FEN state tracking
	CastlingRights CastlingRights `json:"castlingRights"`
	EnPassantSquare string        `json:"enPassantSquare,omitempty"` // e.g., "e3" or ""
	HalfmoveClock   int           `json:"halfmoveClock"`
}

// CastlingRights tracks castling availability
type CastlingRights struct {
	WhiteKingside  bool `json:"whiteKingside"`
	WhiteQueenside bool `json:"whiteQueenside"`
	BlackKingside  bool `json:"blackKingside"`
	BlackQueenside bool `json:"blackQueenside"`
}

// Piece represents a chess piece
type Piece struct {
	Type  string `json:"type"`
	Color string `json:"color"`
}

// Move represents a chess move
type Move struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Piece     string `json:"piece"`
	Captured  string `json:"captured,omitempty"`
	Notation  string `json:"notation"`
}

// Captured represents captured pieces
type Captured struct {
	White []Piece `json:"white"`
	Black []Piece `json:"black"`
}

// NewEngine creates a new chess engine
func NewEngine() *Engine {
	return &Engine{
		games: make(map[string]*GameState),
		uci:   uci.NewLocalEngine(),
	}
}

// NewGame creates a new game and returns its ID
func (e *Engine) NewGame(mode string, difficulty int, playerSide string) string {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Default playerSide to "white" if not specified
	if playerSide == "" {
		playerSide = "white"
	}

	id := generateGameID()
	game := &GameState{
		ID:          id,
		Mode:        mode,
		Difficulty:  difficulty,
		PlayerSide:  playerSide,
		Board:       createInitialBoard(),
		Turn:        "white",
		MoveHistory: []Move{},
		Captured:    Captured{White: []Piece{}, Black: []Piece{}},
		CastlingRights: CastlingRights{
			WhiteKingside:  true,
			WhiteQueenside: true,
			BlackKingside:  true,
			BlackQueenside: true,
		},
		EnPassantSquare: "",
		HalfmoveClock:   0,
		IsCheck:         false,
		IsCheckmate:     false,
		IsStalemate:     false,
		IsDraw:          false,
	}

	e.games[id] = game
	return id
}

// GetBoard returns the current board state
func (e *Engine) GetBoard(gameID string) [][]Piece {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if game, ok := e.games[gameID]; ok {
		return game.Board
	}
	return nil
}

// GetGameState returns the full game state
func (e *Engine) GetGameState(gameID string) *GameState {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if game, ok := e.games[gameID]; ok {
		return game
	}
	return nil
}

// MakeInitialAIMove makes the first AI move if the AI plays white (player picked black)
// Returns nil if no move was made (player plays white or game not found)
func (e *Engine) MakeInitialAIMove(gameID string) *Move {
	e.mu.Lock()
	defer e.mu.Unlock()

	game, ok := e.games[gameID]
	if !ok {
		return nil
	}

	// Only make initial AI move if player chose black (AI plays white)
	if game.PlayerSide != "black" {
		return nil
	}

	// Only make initial move if no moves have been made
	if len(game.MoveHistory) > 0 {
		return nil
	}

	// Make AI move (AI is white)
	aiMove := e.makeAIMove(game)
	return aiMove
}

// MakeMoveResult is the result of making a move
type MakeMoveResult struct {
	Board              [][]Piece `json:"board"`
	Turn               string    `json:"turn"`
	MoveHistory        []Move    `json:"moveHistory"`
	Captured           Captured  `json:"captured"`
	IsCheck            bool      `json:"isCheck"`
	IsCheckmate        bool      `json:"isCheckmate"`
	IsStalemate        bool      `json:"isStalemate"`
	IsDraw             bool      `json:"isDraw"`
	Winner             string    `json:"winner,omitempty"`
	AIMove             *Move     `json:"aiMove,omitempty"`
	PlayerMove         *Move     `json:"playerMove,omitempty"`
	FENBeforeMove      string    `json:"fenBeforeMove"`
	FENAfterPlayerMove string    `json:"fenAfterPlayerMove"`
	FENAfterMove       string    `json:"fenAfterMove"`
	Debug              string    `json:"debug,omitempty"`
}

// GetFEN returns the FEN string for a game state
func (e *Engine) GetFEN(state *GameState) string {
	return stateToFEN(state)
}

// MakeMove makes a move in the game
func (e *Engine) MakeMove(gameID, from, to, promotion string) (*MakeMoveResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	game, ok := e.games[gameID]
	if !ok {
		return nil, fmt.Errorf("game not found")
	}

	// Capture FEN before move
	fenBefore := stateToFEN(game)

	// Validate and apply move
	if err := e.validateAndApplyMove(game, from, to, promotion); err != nil {
		return nil, err
	}

	// Capture FEN after player move
	fenAfterPlayerMove := stateToFEN(game)

	// Get the player's move from history
	var playerMove *Move
	if len(game.MoveHistory) > 0 {
		playerMove = &game.MoveHistory[len(game.MoveHistory)-1]
	}

	result := &MakeMoveResult{
		Board:              game.Board,
		Turn:               game.Turn,
		MoveHistory:        game.MoveHistory,
		Captured:           game.Captured,
		IsCheck:            game.IsCheck,
		IsCheckmate:        game.IsCheckmate,
		IsStalemate:        game.IsStalemate,
		IsDraw:             game.IsDraw,
		Winner:             game.Winner,
		PlayerMove:         playerMove,
		FENBeforeMove:      fenBefore,
		FENAfterPlayerMove: fenAfterPlayerMove,
		FENAfterMove:       fenAfterPlayerMove, // Initially same as player move
	}

	// If AI mode, make AI move (after player move, it's now AI's turn)
	if game.Mode == "ai" && !game.IsCheckmate && !game.IsStalemate && !game.IsDraw {
		// Determine AI side based on playerSide
		aiSide := "black"
		if game.PlayerSide == "black" {
			aiSide = "white"
		}
		// Only make AI move if it's AI's turn
		if game.Turn == aiSide {
			// DEBUG: Store turn before AI move
			turnBeforeAI := game.Turn
			aiMove := e.makeAIMove(game)
			if aiMove != nil {
				result.AIMove = aiMove
				result.Board = game.Board
				result.Turn = game.Turn
				result.IsCheck = game.IsCheck
				result.IsCheckmate = game.IsCheckmate
				result.IsStalemate = game.IsStalemate
				result.IsDraw = game.IsDraw
				result.Winner = game.Winner
				// Update MoveHistory to include AI move
				result.MoveHistory = game.MoveHistory
				// Update Captured to include AI captures
				result.Captured = game.Captured
				// Update FEN after AI move
				result.FENAfterMove = stateToFEN(game)
				// DEBUG
				result.Debug = fmt.Sprintf("AI called with turn=%s, move from %s to %s", turnBeforeAI, aiMove.From, aiMove.To)
			}
		}
	}

	return result, nil
}

// UndoResult is the result of undoing a move
type UndoResult struct {
	Board         [][]Piece `json:"board"`
	Turn          string    `json:"turn"`
	MoveHistory   []Move    `json:"moveHistory"`
	Captured      Captured  `json:"captured"`
	IsCheck       bool      `json:"isCheck"`
	IsCheckmate   bool      `json:"isCheckmate"`
	IsStalemate   bool      `json:"isStalemate"`
	IsDraw        bool      `json:"isDraw"`
	MovesUndone   int       `json:"movesUndone"`
	CurrentFEN    string    `json:"currentFen"`
}

// UndoMove undoes the last move(s)
// In AI mode: undoes both player move AND AI response (2 moves)
// Returns error if no moves to undo
func (e *Engine) UndoMove(gameID string) (*UndoResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	game, ok := e.games[gameID]
	if !ok {
		return nil, fmt.Errorf("game not found")
	}

	if game.Mode != "ai" {
		return nil, fmt.Errorf("undo only available in AI mode")
	}

	if len(game.MoveHistory) == 0 {
		return nil, fmt.Errorf("no moves to undo")
	}

	// Determine how many moves to undo
	// In AI mode, we always undo 2 moves (player + AI) if available
	// If only 1 move exists (player moved but AI hasn't responded yet), undo 1
	movesToUndo := 2
	if len(game.MoveHistory) < 2 {
		movesToUndo = 1
	}

	// Remove the moves from history
	newHistoryLen := len(game.MoveHistory) - movesToUndo
	game.MoveHistory = game.MoveHistory[:newHistoryLen]

	// Completely rebuild game state from scratch
	e.rebuildGameState(game)

	// Generate current FEN
	currentFEN := stateToFEN(game)

	return &UndoResult{
		Board:         game.Board,
		Turn:          game.Turn,
		MoveHistory:   game.MoveHistory,
		Captured:      game.Captured,
		IsCheck:       game.IsCheck,
		IsCheckmate:   game.IsCheckmate,
		IsStalemate:   game.IsStalemate,
		IsDraw:        game.IsDraw,
		MovesUndone:   movesToUndo,
		CurrentFEN:    currentFEN,
	}, nil
}

// rebuildGameState completely rebuilds the game state from move history
// This ensures castling rights, en passant, captured pieces, etc. are all correct
func (e *Engine) rebuildGameState(game *GameState) {
	// Reset to initial state
	game.Board = createInitialBoard()
	game.Turn = "white"
	game.Captured = Captured{White: []Piece{}, Black: []Piece{}}
	game.CastlingRights = CastlingRights{
		WhiteKingside:  true,
		WhiteQueenside: true,
		BlackKingside:  true,
		BlackQueenside: true,
	}
	game.EnPassantSquare = ""
	game.HalfmoveClock = 0
	game.IsCheck = false
	game.IsCheckmate = false
	game.IsStalemate = false
	game.IsDraw = false
	game.Winner = ""

	// Replay all moves to rebuild state
	for _, move := range game.MoveHistory {
		e.applyMoveWithStateTracking(game, move.From, move.To, "")
	}

	// Update game state (check, checkmate, etc.)
	e.updateGameState(game)
}

// applyMoveWithStateTracking applies a move and updates all game state
// This is used when replaying moves to rebuild game state
func (e *Engine) applyMoveWithStateTracking(game *GameState, from, to, promotion string) {
	// Convert algebraic to indices
	// Board: row 0 = rank 8, row 7 = rank 1
	fromCol := int(from[0] - 'a')
	fromRow := int('8' - from[1])
	toCol := int(to[0] - 'a')
	toRow := int('8' - to[1])

	piece := game.Board[fromRow][fromCol]

	// Track captured pieces
	if game.Board[toRow][toCol].Type != "" {
		capturedPiece := game.Board[toRow][toCol]
		if game.Turn == "white" {
			game.Captured.White = append(game.Captured.White, capturedPiece)
		} else {
			game.Captured.Black = append(game.Captured.Black, capturedPiece)
		}
	}

	// Handle castling
	if piece.Type == "king" {
		// Update castling rights
		if piece.Color == "white" {
			game.CastlingRights.WhiteKingside = false
			game.CastlingRights.WhiteQueenside = false
		} else {
			game.CastlingRights.BlackKingside = false
			game.CastlingRights.BlackQueenside = false
		}

		// Move rook for castling
		if abs(toCol-fromCol) == 2 {
			if toCol > fromCol {
				// Kingside castling
				game.Board[toRow][toCol-1] = game.Board[toRow][7]
				game.Board[toRow][7] = Piece{}
			} else {
				// Queenside castling
				game.Board[toRow][toCol+1] = game.Board[toRow][0]
				game.Board[toRow][0] = Piece{}
			}
		}
	}

	// Update castling rights for rook moves
	if piece.Type == "rook" {
		if piece.Color == "white" {
			if from == "h1" {
				game.CastlingRights.WhiteKingside = false
			} else if from == "a1" {
				game.CastlingRights.WhiteQueenside = false
			}
		} else {
			if from == "h8" {
				game.CastlingRights.BlackKingside = false
			} else if from == "a8" {
				game.CastlingRights.BlackQueenside = false
			}
		}
	}

	// Handle en passant capture
	if piece.Type == "pawn" && game.EnPassantSquare == to {
		// Remove the captured pawn
		capturedPawnRow := fromRow
		capturedPawn := game.Board[capturedPawnRow][toCol]
		if game.Turn == "white" {
			game.Captured.White = append(game.Captured.White, capturedPawn)
		} else {
			game.Captured.Black = append(game.Captured.Black, capturedPawn)
		}
		game.Board[capturedPawnRow][toCol] = Piece{}
	}

	// Update en passant square
	game.EnPassantSquare = ""
	if piece.Type == "pawn" && abs(toRow-fromRow) == 2 {
		// Set en passant square
		epRow := (fromRow + toRow) / 2
		game.EnPassantSquare = string('a'+toCol) + string('1'+epRow)
	}

	// Update halfmove clock
	if piece.Type == "pawn" || game.Board[toRow][toCol].Type != "" {
		game.HalfmoveClock = 0
	} else {
		game.HalfmoveClock++
	}

	// Apply the move
	game.Board[toRow][toCol] = piece
	game.Board[fromRow][fromCol] = Piece{}

	// Handle pawn promotion
	if promotion != "" && piece.Type == "pawn" {
		game.Board[toRow][toCol].Type = promotion
	}

	// Switch turn
	if game.Turn == "white" {
		game.Turn = "black"
	} else {
		game.Turn = "white"
	}
}

func (e *Engine) validateAndApplyMove(game *GameState, from, to, promotion string) error {
	// Convert algebraic to indices
	// Board: row 0 = rank 8, row 7 = rank 1
	fromCol := int(from[0] - 'a')
	fromRow := int('8' - from[1])
	toCol := int(to[0] - 'a')
	toRow := int('8' - to[1])

	// Validate move is pseudo-legal
	if !e.isPseudoLegalMove(game, fromRow, fromCol, toRow, toCol) {
		return fmt.Errorf("invalid move: %s to %s", from, to)
	}

	// Apply move
	e.applyMove(game, from, to, promotion)

	// Update game state (check, checkmate, stalemate, draw)
	e.updateGameState(game)

	return nil
}

func (e *Engine) applyMove(game *GameState, from, to, promotion string) {
	// Convert algebraic to indices
	// Board: row 0 = rank 8, row 7 = rank 1
	// Algebraic: '1' = rank 1 = row 7, '8' = rank 8 = row 0
	fromCol := int(from[0] - 'a')
	fromRow := int('8' - from[1])
	toCol := int(to[0] - 'a')
	toRow := int('8' - to[1])

	// Get piece
	piece := game.Board[fromRow][fromCol]

	// Record move
	move := Move{
		From:     from,
		To:       to,
		Piece:    piece.Type,
		Notation: from + to,
	}

	// Check for capture
	if game.Board[toRow][toCol].Type != "" {
		move.Captured = game.Board[toRow][toCol].Type
		if game.Turn == "white" {
			game.Captured.White = append(game.Captured.White, game.Board[toRow][toCol])
		} else {
			game.Captured.Black = append(game.Captured.Black, game.Board[toRow][toCol])
		}
	}

	// Apply move
	game.Board[toRow][toCol] = piece
	game.Board[fromRow][fromCol] = Piece{}

	// Handle promotion
	if promotion != "" && piece.Type == "pawn" {
		game.Board[toRow][toCol].Type = promotion
	}

	game.MoveHistory = append(game.MoveHistory, move)

	// Switch turn
	if game.Turn == "white" {
		game.Turn = "black"
	} else {
		game.Turn = "white"
	}
}

func (e *Engine) makeAIMove(game *GameState) *Move {
	// Get AI move using UCI interface
	depth := getDepthForDifficulty(game.Difficulty)
	// Convert board to uci.Piece format
	uciBoard := convertToUCIBoard(game.Board)

	// DEBUG: Log what we're passing to the AI
	// fmt.Printf("makeAIMove: game.Turn=%s, depth=%d\n", game.Turn, depth)

	moveStr := e.uci.GetBestMove(uciBoard, game.Turn, depth)

	if moveStr == "" {
		return nil
	}

	from := moveStr[:2]
	to := moveStr[2:4]
	promotion := ""
	if len(moveStr) > 4 {
		promotion = string(moveStr[4])
	}

	e.applyMove(game, from, to, promotion)

	// Find the last move
	if len(game.MoveHistory) > 0 {
		return &game.MoveHistory[len(game.MoveHistory)-1]
	}
	return nil
}

func getDepthForDifficulty(difficulty int) int {
	switch difficulty {
	case 1:
		return 2
	case 2:
		return 4
	case 3:
		return 6
	default:
		return 2
	}
}

func generateGameID() string {
	// Simple ID generation - in production, use UUID
	return fmt.Sprintf("game_%d", len(make(map[string]*GameState))+1)
}

func createInitialBoard() [][]Piece {
	board := make([][]Piece, 8)
	for i := range board {
		board[i] = make([]Piece, 8)
	}

	// Set up pawns
	for col := 0; col < 8; col++ {
		board[1][col] = Piece{Type: "pawn", Color: "black"}
		board[6][col] = Piece{Type: "pawn", Color: "white"}
	}

	// Set up other pieces
	backRank := []string{"rook", "knight", "bishop", "queen", "king", "bishop", "knight", "rook"}
	for col := 0; col < 8; col++ {
		board[0][col] = Piece{Type: backRank[col], Color: "black"}
		board[7][col] = Piece{Type: backRank[col], Color: "white"}
	}

	return board
}

// convertToUCIBoard converts engine.Piece board to uci.Piece board
func convertToUCIBoard(board [][]Piece) [][]uci.Piece {
	uciBoard := make([][]uci.Piece, 8)
	for i := range uciBoard {
		uciBoard[i] = make([]uci.Piece, 8)
		for j := range uciBoard[i] {
			uciBoard[i][j] = uci.Piece{
				Type:  board[i][j].Type,
				Color: board[i][j].Color,
			}
		}
	}
	return uciBoard
}

// updateGameState checks and updates game state (check, checkmate, stalemate, draw)
func (e *Engine) updateGameState(game *GameState) {
	// Check if either king has been captured
	whiteKingPos := e.findKing(game.Board, "white")
	blackKingPos := e.findKing(game.Board, "black")

	// If a king is captured, end the game immediately
	if whiteKingPos == nil && blackKingPos != nil {
		game.IsCheckmate = true
		game.Winner = "black"
		return
	}
	if whiteKingPos != nil && blackKingPos == nil {
		game.IsCheckmate = true
		game.Winner = "white"
		return
	}
	// If both kings are missing (shouldn't happen), treat as draw
	if whiteKingPos == nil && blackKingPos == nil {
		game.IsStalemate = true
		return
	}

	// First check if current player's king is in check
	game.IsCheck = e.isKingInCheck(game, game.Turn)

	// Check for checkmate or stalemate
	hasLegalMoves := e.hasLegalMoves(game)

	if !hasLegalMoves {
		if game.IsCheck {
			game.IsCheckmate = true
			game.Winner = e.oppositeColor(game.Turn)
		} else {
			game.IsStalemate = true
		}
	}

	// Check for draw by 50-move rule (100 halfmoves)
	if game.HalfmoveClock >= 100 {
		game.IsDraw = true
	}

	// Check for insufficient material (simple cases)
	if e.isInsufficientMaterial(game) {
		game.IsDraw = true
	}
}

// isKingInCheck checks if the king of the given color is in check
func (e *Engine) isKingInCheck(game *GameState, color string) bool {
	// Find the king's position
	kingPos := e.findKing(game.Board, color)
	if kingPos == nil {
		return false // King not found (shouldn't happen)
	}

	// Check if any opponent piece can attack the king
	opponentColor := e.oppositeColor(color)
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := game.Board[row][col]
			if piece.Color == opponentColor && piece.Type != "" {
				if e.canSquareBeAttacked(game, row, col, kingPos.row, kingPos.col) {
					return true
				}
			}
		}
	}

	return false
}

// position represents a board position
type position struct {
	row int
	col int
}

// findKing finds the position of the king for the given color
func (e *Engine) findKing(board [][]Piece, color string) *position {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Type == "king" && piece.Color == color {
				return &position{row, col}
			}
		}
	}
	return nil
}

// canSquareBeAttacked checks if a piece at from can attack the square at (toRow, toCol)
func (e *Engine) canSquareBeAttacked(game *GameState, fromRow, fromCol, toRow, toCol int) bool {
	piece := game.Board[fromRow][fromCol]
	if piece.Type == "" {
		return false
	}

	switch piece.Type {
	case "pawn":
		return e.canPawnAttack(game, fromRow, fromCol, toRow, toCol, piece.Color)
	case "knight":
		return e.canKnightAttack(fromRow, fromCol, toRow, toCol)
	case "bishop":
		return e.canBishopAttack(game.Board, fromRow, fromCol, toRow, toCol)
	case "rook":
		return e.canRookAttack(game.Board, fromRow, fromCol, toRow, toCol)
	case "queen":
		return e.canQueenAttack(game.Board, fromRow, fromCol, toRow, toCol)
	case "king":
		return e.canKingAttack(fromRow, fromCol, toRow, toCol)
	}
	return false
}

func (e *Engine) canPawnAttack(game *GameState, fromRow, fromCol, toRow, toCol int, color string) bool {
	direction := 1
	if color == "white" {
		direction = -1
	}
	return (fromRow+direction == toRow) && (fromCol-1 == toCol || fromCol+1 == toCol)
}

func (e *Engine) canKnightAttack(fromRow, fromCol, toRow, toCol int) bool {
	dr := abs(toRow - fromRow)
	dc := abs(toCol - fromCol)
	return (dr == 2 && dc == 1) || (dr == 1 && dc == 2)
}

func (e *Engine) canBishopAttack(board [][]Piece, fromRow, fromCol, toRow, toCol int) bool {
	if !e.isDiagonal(fromRow, fromCol, toRow, toCol) {
		return false
	}
	return e.isPathClear(board, fromRow, fromCol, toRow, toCol)
}

func (e *Engine) canRookAttack(board [][]Piece, fromRow, fromCol, toRow, toCol int) bool {
	if !e.isStraight(fromRow, fromCol, toRow, toCol) {
		return false
	}
	return e.isPathClear(board, fromRow, fromCol, toRow, toCol)
}

func (e *Engine) canQueenAttack(board [][]Piece, fromRow, fromCol, toRow, toCol int) bool {
	return e.canBishopAttack(board, fromRow, fromCol, toRow, toCol) ||
		e.canRookAttack(board, fromRow, fromCol, toRow, toCol)
}

func (e *Engine) canKingAttack(fromRow, fromCol, toRow, toCol int) bool {
	return abs(toRow-fromRow) <= 1 && abs(toCol-fromCol) <= 1
}

func (e *Engine) isDiagonal(fromRow, fromCol, toRow, toCol int) bool {
	return abs(toRow-fromRow) == abs(toCol-fromCol)
}

func (e *Engine) isStraight(fromRow, fromCol, toRow, toCol int) bool {
	return fromRow == toRow || fromCol == toCol
}

func (e *Engine) isPathClear(board [][]Piece, fromRow, fromCol, toRow, toCol int) bool {
	dr := sign(toRow - fromRow)
	dc := sign(toCol - fromCol)

	r, c := fromRow+dr, fromCol+dc
	for r != toRow || c != toCol {
		if board[r][c].Type != "" {
			return false
		}
		r += dr
		c += dc
	}
	return true
}

func (e *Engine) hasLegalMoves(game *GameState) bool {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := game.Board[row][col]
			if piece.Color == game.Turn && piece.Type != "" {
				// Try all possible destinations
				for toRow := 0; toRow < 8; toRow++ {
					for toCol := 0; toCol < 8; toCol++ {
						if e.isPseudoLegalMove(game, row, col, toRow, toCol) {
							// Make move on a temporary board
							tempBoard := e.copyBoard(game.Board)
							tempBoard[toRow][toCol] = tempBoard[row][col]
							tempBoard[row][col] = Piece{}

							// Check if king would still be in check after move
							if !e.wouldBeInCheck(tempBoard, game.Turn) {
								return true
							}
						}
					}
				}
			}
		}
	}
	return false
}

func (e *Engine) isPseudoLegalMove(game *GameState, fromRow, fromCol, toRow, toCol int) bool {
	piece := game.Board[fromRow][fromCol]
	target := game.Board[toRow][toCol]

	// Can't capture own piece
	if target.Color == piece.Color {
		return false
	}

	// Can't stay on same square
	if fromRow == toRow && fromCol == toCol {
		return false
	}

	switch piece.Type {
	case "pawn":
		return e.isPawnMove(game, fromRow, fromCol, toRow, toCol, piece.Color)
	case "knight":
		return e.canKnightAttack(fromRow, fromCol, toRow, toCol)
	case "bishop":
		return e.isDiagonal(fromRow, fromCol, toRow, toCol) && e.isPathClear(game.Board, fromRow, fromCol, toRow, toCol)
	case "rook":
		return e.isStraight(fromRow, fromCol, toRow, toCol) && e.isPathClear(game.Board, fromRow, fromCol, toRow, toCol)
	case "queen":
		return (e.isDiagonal(fromRow, fromCol, toRow, toCol) || e.isStraight(fromRow, fromCol, toRow, toCol)) &&
			e.isPathClear(game.Board, fromRow, fromCol, toRow, toCol)
	case "king":
		return e.canKingAttack(fromRow, fromCol, toRow, toCol)
	}
	return false
}

func (e *Engine) isPawnMove(game *GameState, fromRow, fromCol, toRow, toCol int, color string) bool {
	direction := 1
	if color == "white" {
		direction = -1
	}

	// Forward move
	if fromCol == toCol {
		// Single step
		if toRow == fromRow+direction && game.Board[toRow][toCol].Type == "" {
			return true
		}
		// Double step from starting position
		startRow := 6
		if color == "black" {
			startRow = 1
		}
		if fromRow == startRow && toRow == fromRow+2*direction &&
			game.Board[toRow][toCol].Type == "" && game.Board[fromRow+direction][fromCol].Type == "" {
			return true
		}
	}

	// Capture
	if abs(toCol-fromCol) == 1 && toRow == fromRow+direction {
		if game.Board[toRow][toCol].Type != "" {
			return true
		}
		// En passant
		if game.EnPassantSquare != "" {
			epCol := int(game.EnPassantSquare[0] - 'a')
			epRow := int(game.EnPassantSquare[1] - '1')
			if toRow == epRow && toCol == epCol {
				return true
			}
		}
	}

	return false
}

func (e *Engine) wouldBeInCheck(board [][]Piece, color string) bool {
	kingPos := e.findKing(board, color)
	if kingPos == nil {
		return false
	}

	opponentColor := e.oppositeColor(color)
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Color == opponentColor && piece.Type != "" {
				// Use a simplified attack check for the temporary board
				if e.canPieceAttackSquare(piece, row, col, kingPos.row, kingPos.col, board) {
					return true
				}
			}
		}
	}
	return false
}

func (e *Engine) canPieceAttackSquare(piece Piece, fromRow, fromCol, toRow, toCol int, board [][]Piece) bool {
	switch piece.Type {
	case "pawn":
		direction := 1
		if piece.Color == "white" {
			direction = -1
		}
		return (fromRow+direction == toRow) && (fromCol-1 == toCol || fromCol+1 == toCol)
	case "knight":
		return e.canKnightAttack(fromRow, fromCol, toRow, toCol)
	case "bishop":
		return e.isDiagonal(fromRow, fromCol, toRow, toCol) && e.isPathClear(board, fromRow, fromCol, toRow, toCol)
	case "rook":
		return e.isStraight(fromRow, fromCol, toRow, toCol) && e.isPathClear(board, fromRow, fromCol, toRow, toCol)
	case "queen":
		return (e.isDiagonal(fromRow, fromCol, toRow, toCol) || e.isStraight(fromRow, fromCol, toRow, toCol)) &&
			e.isPathClear(board, fromRow, fromCol, toRow, toCol)
	case "king":
		return e.canKingAttack(fromRow, fromCol, toRow, toCol)
	}
	return false
}

func (e *Engine) copyBoard(board [][]Piece) [][]Piece {
	newBoard := make([][]Piece, 8)
	for i := range board {
		newBoard[i] = make([]Piece, 8)
		copy(newBoard[i], board[i])
	}
	return newBoard
}

func (e *Engine) isInsufficientMaterial(game *GameState) bool {
	// Simple check: king vs king, king + minor piece vs king
	whitePieces, blackPieces := e.countPieces(game.Board)

	// King vs king
	if whitePieces == 1 && blackPieces == 1 {
		return true
	}

	// King + minor piece vs king
	if (whitePieces == 1 && blackPieces == 2 && e.hasOnlyMinorPieces(game.Board, "black")) ||
		(blackPieces == 1 && whitePieces == 2 && e.hasOnlyMinorPieces(game.Board, "white")) {
		return true
	}

	return false
}

func (e *Engine) countPieces(board [][]Piece) (white, black int) {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Type != "" && piece.Type != "king" {
				if piece.Color == "white" {
					white++
				} else {
					black++
				}
			}
		}
	}
	// Always count kings
	white++
	black++
	return
}

func (e *Engine) hasOnlyMinorPieces(board [][]Piece, color string) bool {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Color == color && piece.Type != "" && piece.Type != "king" {
				if piece.Type != "bishop" && piece.Type != "knight" {
					return false
				}
			}
		}
	}
	return true
}

func (e *Engine) oppositeColor(color string) string {
	if color == "white" {
		return "black"
	}
	return "white"
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sign(x int) int {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

// stateToFEN converts a GameState to FEN notation
func stateToFEN(state *GameState) string {
	var fen strings.Builder

	// Piece placement (from rank 8 to rank 1)
	// Board: row 0 = rank 8, row 7 = rank 1
	for row := 0; row < 8; row++ {
		empty := 0
		for col := 0; col < 8; col++ {
			piece := state.Board[row][col]
			if piece.Type == "" {
				empty++
			} else {
				if empty > 0 {
					fen.WriteString(fmt.Sprintf("%d", empty))
					empty = 0
				}
				fen.WriteString(pieceToFENChar(piece))
			}
		}
		if empty > 0 {
			fen.WriteString(fmt.Sprintf("%d", empty))
		}
		if row < 7 {
			fen.WriteString("/")
		}
	}

	// Turn
	fen.WriteString(" ")
	if state.Turn == "white" {
		fen.WriteString("w")
	} else {
		fen.WriteString("b")
	}

	// Castling availability
	fen.WriteString(" ")
	castling := ""
	if state.CastlingRights.WhiteKingside {
		castling += "K"
	}
	if state.CastlingRights.WhiteQueenside {
		castling += "Q"
	}
	if state.CastlingRights.BlackKingside {
		castling += "k"
	}
	if state.CastlingRights.BlackQueenside {
		castling += "q"
	}
	if castling == "" {
		castling = "-"
	}
	fen.WriteString(castling)

	// En passant target square
	fen.WriteString(" ")
	if state.EnPassantSquare != "" {
		fen.WriteString(state.EnPassantSquare)
	} else {
		fen.WriteString("-")
	}

	// Halfmove clock
	fen.WriteString(fmt.Sprintf(" %d", state.HalfmoveClock))

	// Fullmove number
	fen.WriteString(fmt.Sprintf(" %d", len(state.MoveHistory)/2+1))

	return fen.String()
}

func pieceToFENChar(piece Piece) string {
	chars := map[string]string{
		"pawn":   "p",
		"knight": "n",
		"bishop": "b",
		"rook":   "r",
		"queen":  "q",
		"king":   "k",
	}
	char := chars[piece.Type]
	if piece.Color == "white" {
		return strings.ToUpper(char)
	}
	return char
}
