package engine

import (
	"fmt"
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
	Board        [][]Piece    `json:"board"`
	Turn         string       `json:"turn"`
	MoveHistory  []Move       `json:"moveHistory"`
	Captured     Captured     `json:"captured"`
	IsCheck      bool         `json:"isCheck"`
	IsCheckmate  bool         `json:"isCheckmate"`
	IsStalemate  bool         `json:"isStalemate"`
	Winner       string       `json:"winner,omitempty"`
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
func (e *Engine) NewGame(mode string, difficulty int) string {
	e.mu.Lock()
	defer e.mu.Unlock()

	id := generateGameID()
	game := &GameState{
		ID:          id,
		Mode:        mode,
		Difficulty:  difficulty,
		Board:       createInitialBoard(),
		Turn:        "white",
		MoveHistory: []Move{},
		Captured:    Captured{White: []Piece{}, Black: []Piece{}},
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

// MakeMoveResult is the result of making a move
type MakeMoveResult struct {
	Board       [][]Piece `json:"board"`
	Turn        string    `json:"turn"`
	MoveHistory []Move    `json:"moveHistory"`
	IsCheck     bool      `json:"isCheck"`
	IsCheckmate bool      `json:"isCheckmate"`
	IsStalemate bool      `json:"isStalemate"`
	AIMove      *Move     `json:"aiMove,omitempty"`
}

// MakeMove makes a move in the game
func (e *Engine) MakeMove(gameID, from, to, promotion string) (*MakeMoveResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	game, ok := e.games[gameID]
	if !ok {
		return nil, fmt.Errorf("game not found")
	}

	// Validate and apply move
	if err := e.validateAndApplyMove(game, from, to, promotion); err != nil {
		return nil, err
	}

	result := &MakeMoveResult{
		Board:       game.Board,
		Turn:        game.Turn,
		MoveHistory: game.MoveHistory,
		IsCheck:     game.IsCheck,
		IsCheckmate: game.IsCheckmate,
		IsStalemate: game.IsStalemate,
	}

	// If AI mode, make AI move
	if game.Mode == "ai" && !game.IsCheckmate && !game.IsStalemate {
		aiMove := e.makeAIMove(game)
		if aiMove != nil {
			result.AIMove = aiMove
			result.Turn = game.Turn
			result.IsCheck = game.IsCheck
			result.IsCheckmate = game.IsCheckmate
			result.IsStalemate = game.IsStalemate
		}
	}

	return result, nil
}

// UndoResult is the result of undoing a move
type UndoResult struct {
	Board       [][]Piece `json:"board"`
	Turn        string    `json:"turn"`
	MoveHistory []Move    `json:"moveHistory"`
}

// UndoMove undoes the last move(s)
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

	// Undo both player move and AI move
	if len(game.MoveHistory) >= 2 {
		game.MoveHistory = game.MoveHistory[:len(game.MoveHistory)-2]
		// Rebuild board from remaining moves
		game.Board = createInitialBoard()
		game.Turn = "white"
		for _, move := range game.MoveHistory {
			e.applyMove(game, move.From, move.To, "")
		}
	}

	return &UndoResult{
		Board:       game.Board,
		Turn:        game.Turn,
		MoveHistory: game.MoveHistory,
	}, nil
}

func (e *Engine) validateAndApplyMove(game *GameState, from, to, promotion string) error {
	// TODO: Implement full move validation
	// For now, just apply the move
	e.applyMove(game, from, to, promotion)
	return nil
}

func (e *Engine) applyMove(game *GameState, from, to, promotion string) {
	// Convert algebraic to indices
	fromCol := int(from[0] - 'a')
	fromRow := int(from[1] - '1')
	toCol := int(to[0] - 'a')
	toRow := int(to[1] - '1')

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
