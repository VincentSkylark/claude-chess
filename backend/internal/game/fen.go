package game

import (
	"fmt"
	"strings"

	"chess-game/internal/engine"
)

// BoardToFEN converts a board state to FEN notation
func BoardToFEN(state *engine.GameState) string {
	var fen strings.Builder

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

	// Castling availability (simplified - assume all available unless kings/rooks moved)
	fen.WriteString(" KQkq")

	// En passant (simplified - not tracking yet)
	fen.WriteString(" -")

	// Halfmove clock (simplified)
	fen.WriteString(" 0")

	// Fullmove number
	fen.WriteString(fmt.Sprintf(" %d", len(state.MoveHistory)/2+1))

	return fen.String()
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
