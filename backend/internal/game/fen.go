package game

import (
	"fmt"
	"strings"

	"chess-game/internal/engine"
)

// CastlingRights tracks castling availability
type CastlingRights struct {
	WhiteKingside  bool
	WhiteQueenside bool
	BlackKingside  bool
	BlackQueenside bool
}

// EnPassantTarget tracks the en passant target square
type EnPassantTarget struct {
	Valid  bool
	Square string // e.g., "e3"
}

// FENState represents the complete FEN state for proper serialization
type FENState struct {
	Castling      CastlingRights
	EnPassant     EnPassantTarget
	HalfmoveClock int
}

// GameWithFENState extends GameState with FEN-specific state
type GameWithFENState struct {
	State *engine.GameState
	FEN   *FENState
}

// BoardToFEN converts a board state to FEN notation
// This version requires full FEN state for accuracy
func BoardToFENWithState(gameState *GameWithFENState) string {
	var fen strings.Builder
	state := gameState.State
	fenState := gameState.FEN

	// Piece placement
	for row := 7; row >= 0; row-- {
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
		if row > 0 {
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
	if fenState.Castling.WhiteKingside {
		castling += "K"
	}
	if fenState.Castling.WhiteQueenside {
		castling += "Q"
	}
	if fenState.Castling.BlackKingside {
		castling += "k"
	}
	if fenState.Castling.BlackQueenside {
		castling += "q"
	}
	if castling == "" {
		castling = "-"
	}
	fen.WriteString(castling)

	// En passant target square
	fen.WriteString(" ")
	if fenState.EnPassant.Valid {
		fen.WriteString(fenState.EnPassant.Square)
	} else {
		fen.WriteString("-")
	}

	// Halfmove clock (since last pawn move or capture)
	fen.WriteString(fmt.Sprintf(" %d", fenState.HalfmoveClock))

	// Fullmove number
	fen.WriteString(fmt.Sprintf(" %d", len(state.MoveHistory)/2+1))

	return fen.String()
}

// BoardToFEN converts a board state to FEN notation (simplified version for initial state)
func BoardToFEN(state *engine.GameState) string {
	// Create a default FEN state for new games
	fenState := &FENState{
		Castling: CastlingRights{
			WhiteKingside:  true,
			WhiteQueenside: true,
			BlackKingside:  true,
			BlackQueenside: true,
		},
		EnPassant:     EnPassantTarget{Valid: false},
		HalfmoveClock: 0,
	}

	// Check if kings/rooks have moved (simplified - in a full implementation, track this)
	// For now, assume initial castling rights
	gameState := &GameWithFENState{
		State: state,
		FEN:   fenState,
	}

	return BoardToFENWithState(gameState)
}

// FENToBoard converts a FEN string to a board state
// Returns: board, turn, castling, enPassant, halfmove, fullmove, error
func FENToBoard(fen string) ([][]engine.Piece, string, CastlingRights, EnPassantTarget, int, int, error) {
	parts := strings.Split(fen, " ")
	if len(parts) != 6 {
		return nil, "", CastlingRights{}, EnPassantTarget{}, 0, 0, fmt.Errorf("invalid FEN: must have 6 parts")
	}

	// Parse board
	board := make([][]engine.Piece, 8)
	for i := range board {
		board[i] = make([]engine.Piece, 8)
	}

	rows := strings.Split(parts[0], "/")
	for i, row := range rows {
		if len(row) > 8 {
			return nil, "", CastlingRights{}, EnPassantTarget{}, 0, 0, fmt.Errorf("invalid FEN: row too long")
		}

		col := 0
		for _, char := range row {
			if char >= '1' && char <= '8' {
				empty := int(char - '0')
				col += empty
			} else {
				board[7-i][col] = charToPiece(char)
				col++
			}
		}
	}

	// Parse turn
	turn := "white"
	if parts[1] == "b" {
		turn = "black"
	}

	// Parse castling
	castling := CastlingRights{}
	if parts[2] != "-" {
		for _, char := range parts[2] {
			switch char {
			case 'K':
				castling.WhiteKingside = true
			case 'Q':
				castling.WhiteQueenside = true
			case 'k':
				castling.BlackKingside = true
			case 'q':
				castling.BlackQueenside = true
			}
		}
	}

	// Parse en passant
	enPassant := EnPassantTarget{Valid: false}
	if parts[3] != "-" {
		enPassant.Valid = true
		enPassant.Square = parts[3]
	}

	// Parse clocks
	var halfmove, fullmove int
	fmt.Sscanf(parts[4], "%d", &halfmove)
	fmt.Sscanf(parts[5], "%d", &fullmove)

	return board, turn, castling, enPassant, halfmove, fullmove, nil
}

func charToPiece(char rune) engine.Piece {
	pieceMap := map[rune]engine.Piece{
		'P': {Type: "pawn", Color: "white"},
		'N': {Type: "knight", Color: "white"},
		'B': {Type: "bishop", Color: "white"},
		'R': {Type: "rook", Color: "white"},
		'Q': {Type: "queen", Color: "white"},
		'K': {Type: "king", Color: "white"},
		'p': {Type: "pawn", Color: "black"},
		'n': {Type: "knight", Color: "black"},
		'b': {Type: "bishop", Color: "black"},
		'r': {Type: "rook", Color: "black"},
		'q': {Type: "queen", Color: "black"},
		'k': {Type: "king", Color: "black"},
	}

	if piece, ok := pieceMap[char]; ok {
		return piece
	}
	return engine.Piece{}
}

func pieceToFENChar(piece engine.Piece) string {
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
