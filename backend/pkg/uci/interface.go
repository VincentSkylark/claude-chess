package uci

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

// Interface defines the UCI protocol interface for chess engines
type Interface interface {
	// Initialize prepares the engine for use (sends 'uci' and 'isready')
	Initialize() error

	// GetBestMove returns the best move for the given position
	// board is the current board state, turn is "white" or "black", depth is search depth
	GetBestMove(board [][]Piece, turn string, depth int) string

	// SetOption sets a UCI option (sends 'setoption name X value Y')
	SetOption(name, value string) error

	// Quit shuts down the engine (sends 'quit')
	Quit() error

	// IsReady checks if the engine is ready
	IsReady() bool
}

// Piece represents a chess piece for UCI
type Piece struct {
	Type  string
	Color string
}

// UCIEngine represents an external UCI-compatible chess engine
type UCIEngine struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stdout    *bufio.Reader
	stderr    *bufio.Reader
	ready     bool
	mu        sync.Mutex
	name      string
	options   map[string]string
}

// NewUCIEngine creates a new external UCI engine instance
func NewUCIEngine(enginePath string) (*UCIEngine, error) {
	cmd := exec.Command(enginePath)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start engine: %w", err)
	}

	return &UCIEngine{
		cmd:     cmd,
		stdin:   stdin,
		stdout:  bufio.NewReader(stdout),
		stderr:  bufio.NewReader(stderr),
		ready:   false,
		options: make(map[string]string),
	}, nil
}

// Initialize sends UCI initialization commands
func (e *UCIEngine) Initialize() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Send 'uci' command
	if err := e.sendCommand("uci"); err != nil {
		return err
	}

	// Wait for 'uciok' response
	for {
		line, err := e.stdout.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read uciok: %w", err)
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "id name ") {
			e.name = strings.TrimPrefix(line, "id name ")
		}
		if line == "uciok" {
			break
		}
	}

	// Send 'isready' command
	if err := e.sendCommand("isready"); err != nil {
		return err
	}

	// Wait for 'readyok' response
	for {
		line, err := e.stdout.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read readyok: %w", err)
		}
		if strings.TrimSpace(line) == "readyok" {
			break
		}
	}

	e.ready = true
	return nil
}

// GetBestMove returns the best move using UCI 'go' command
func (e *UCIEngine) GetBestMove(board [][]Piece, turn string, depth int) string {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Convert board to FEN notation
	fen := boardToFEN(board, turn)

	// Send position command
	if err := e.sendCommand(fmt.Sprintf("position fen %s", fen)); err != nil {
		return ""
	}

	// Send go command with depth
	if err := e.sendCommand(fmt.Sprintf("go depth %d", depth)); err != nil {
		return ""
	}

	// Read until we get 'bestmove'
	for {
		line, err := e.stdout.ReadString('\n')
		if err != nil {
			return ""
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "bestmove ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return parts[1]
			}
		}
	}
}

// SetOption sets a UCI option
func (e *UCIEngine) SetOption(name, value string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	cmd := fmt.Sprintf("setoption name %s value %s", name, value)
	if err := e.sendCommand(cmd); err != nil {
		return err
	}

	e.options[name] = value
	return nil
}

// Quit shuts down the engine
func (e *UCIEngine) Quit() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if err := e.sendCommand("quit"); err != nil {
		return err
	}

	return e.cmd.Wait()
}

// IsReady returns whether the engine is ready
func (e *UCIEngine) IsReady() bool {
	return e.ready
}

// GetName returns the engine name
func (e *UCIEngine) GetName() string {
	return e.name
}

func (e *UCIEngine) sendCommand(cmd string) error {
	_, err := fmt.Fprintln(e.stdin, cmd)
	return err
}

// LocalEngine is a built-in chess engine implementation
type LocalEngine struct {
	initialized bool
	board       [][]Piece
	turn        string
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

// GetBestMove returns the best move using minimax with alpha-beta pruning
func (e *LocalEngine) GetBestMove(board [][]Piece, turn string, depth int) string {
	e.board = copyBoard(board)
	e.turn = turn

	bestMove := ""
	bestScore := -100000
	if turn == "black" {
		bestScore = 100000
	}

	// Get all legal moves for current player
	moves := e.getAllLegalMoves(board, turn)

	// Debug: print what turn and how many moves
	fmt.Printf("GetBestMove: turn=%s, numMoves=%d\n", turn, len(moves))
	if len(moves) > 0 {
		fmt.Printf("First few moves: %v\n", moves[:min(5, len(moves))])
	}

	for _, move := range moves {
		// Make the move
		newBoard := e.makeMove(board, move)
		nextTurn := "black"
		if turn == "black" {
			nextTurn = "white"
		}

		// Evaluate with minimax
		score := e.minimax(newBoard, depth-1, -100000, 100000, turn == "white", nextTurn)

		// Update best move
		if turn == "white" {
			if score > bestScore {
				bestScore = score
				bestMove = move
			}
		} else {
			if score < bestScore {
				bestScore = score
				bestMove = move
			}
		}
	}

	return bestMove
}

// SetOption sets an engine option (placeholder for local engine)
func (e *LocalEngine) SetOption(name, value string) error {
	return nil
}

// Quit shuts down the engine
func (e *LocalEngine) Quit() error {
	e.initialized = false
	return nil
}

// IsReady returns whether the engine is ready
func (e *LocalEngine) IsReady() bool {
	return e.initialized
}

// minimax with alpha-beta pruning
func (e *LocalEngine) minimax(board [][]Piece, depth int, alpha, beta int, maximizing bool, turn string) int {
	if depth == 0 {
		return e.evaluateBoard(board)
	}

	moves := e.getAllLegalMoves(board, turn)

	if len(moves) == 0 {
		// No legal moves - checkmate or stalemate
		if e.isInCheck(board, turn) {
			if maximizing {
				return -100000 // Checkmate against us
			}
			return 100000 // Checkmate for us
		}
		return 0 // Stalemate
	}

	nextTurn := "black"
	if turn == "black" {
		nextTurn = "white"
	}

	if maximizing {
		maxEval := -100000
		for _, move := range moves {
			newBoard := e.makeMove(board, move)
			eval := e.minimax(newBoard, depth-1, alpha, beta, false, nextTurn)
			maxEval = max(maxEval, eval)
			alpha = max(alpha, eval)
			if beta <= alpha {
				break
			}
		}
		return maxEval
	} else {
		minEval := 100000
		for _, move := range moves {
			newBoard := e.makeMove(board, move)
			eval := e.minimax(newBoard, depth-1, alpha, beta, true, nextTurn)
			minEval = min(minEval, eval)
			beta = min(beta, eval)
			if beta <= alpha {
				break
			}
		}
		return minEval
	}
}

// evaluateBoard returns a numerical evaluation of the board position
func (e *LocalEngine) evaluateBoard(board [][]Piece) int {
	score := 0

	pieceValues := map[string]int{
		"pawn":   100,
		"knight": 320,
		"bishop": 330,
		"rook":   500,
		"queen":  900,
		"king":   20000,
	}

	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Type != "" {
				value := pieceValues[piece.Type]
				// Add positional bonuses
				value += e.getPositionBonus(piece, row, col)

				if piece.Color == "white" {
					score += value
				} else {
					score -= value
				}
			}
		}
	}

	return score
}

// getPositionBonus returns positional bonus for piece placement
func (e *LocalEngine) getPositionBonus(piece Piece, row, col int) int {
	// Center control bonus for pawns and knights
	centerBonus := 0
	distFromCenter := abs(3.5-float64(row)) + abs(3.5-float64(col))

	switch piece.Type {
	case "pawn":
		// Pawns get bonus for advancing
		// White pawns advance from row 1 to row 7 (higher row = more advanced)
		// Black pawns advance from row 6 to row 0 (lower row = more advanced)
		if piece.Color == "white" {
			centerBonus = row * 10 // Higher row = more advanced for white
		} else {
			centerBonus = (7 - row) * 10 // Lower row = more advanced for black
		}
	case "knight":
		// Knights get bonus for being near center
		centerBonus = int((7 - distFromCenter) * 8)
	case "bishop":
		// Bishops get bonus for being on long diagonals
		centerBonus = int((7 - distFromCenter) * 5)
	}

	return centerBonus
}

// getAllLegalMoves returns all legal moves for a player
func (e *LocalEngine) getAllLegalMoves(board [][]Piece, turn string) []string {
	moves := []string{}

	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece.Type != "" && piece.Color == turn {
				pieceMoves := e.getLegalMoves(board, row, col, turn)
				moves = append(moves, pieceMoves...)
			}
		}
	}

	return moves
}

// getLegalMoves returns legal moves for a specific piece
func (e *LocalEngine) getLegalMoves(board [][]Piece, row, col int, turn string) []string {
	moves := []string{}
	piece := board[row][col]

	switch piece.Type {
	case "pawn":
		moves = e.getPawnMoves(board, row, col, turn)
	case "knight":
		moves = e.getKnightMoves(board, row, col, turn)
	case "bishop":
		moves = e.getBishopMoves(board, row, col, turn)
	case "rook":
		moves = e.getRookMoves(board, row, col, turn)
	case "queen":
		moves = e.getQueenMoves(board, row, col, turn)
	case "king":
		moves = e.getKingMoves(board, row, col, turn)
	}

	return moves
}

func (e *LocalEngine) getPawnMoves(board [][]Piece, row, col int, turn string) []string {
	moves := []string{}
	// Board: row 0 = rank 8 (black back rank), row 7 = rank 1 (white back rank)
	// White pawns on row 6 (rank 2) move toward row 0 (rank 8) - negative direction
	// Black pawns on row 1 (rank 7) move toward row 7 (rank 1) - positive direction
	direction := -1
	startRow := 6
	if turn == "black" {
		direction = 1
		startRow = 1
	}

	// Forward move
	newRow := row + direction
	if newRow >= 0 && newRow < 8 && board[newRow][col].Type == "" {
		moves = append(moves, e.toUCI(row, col, newRow, col))

		// Double move from start
		if row == startRow {
			doubleRow := row + 2*direction
			if doubleRow >= 0 && doubleRow < 8 && board[doubleRow][col].Type == "" {
				moves = append(moves, e.toUCI(row, col, doubleRow, col))
			}
		}
	}

	// Captures
	for dc := -1; dc <= 1; dc += 2 {
		newCol := col + dc
		if newCol >= 0 && newCol < 8 && newRow >= 0 && newRow < 8 {
			target := board[newRow][newCol]
			if target.Type != "" && target.Color != turn {
				moves = append(moves, e.toUCI(row, col, newRow, newCol))
			}
		}
	}

	return moves
}

func (e *LocalEngine) getKnightMoves(board [][]Piece, row, col int, turn string) []string {
	moves := []string{}
	knightOffsets := [][2]int{{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2}, {1, -2}, {1, 2}, {2, -1}, {2, 1}}

	for _, offset := range knightOffsets {
		newRow, newCol := row+offset[0], col+offset[1]
		if newRow >= 0 && newRow < 8 && newCol >= 0 && newCol < 8 {
			target := board[newRow][newCol]
			if target.Type == "" || target.Color != turn {
				moves = append(moves, e.toUCI(row, col, newRow, newCol))
			}
		}
	}

	return moves
}

func (e *LocalEngine) getBishopMoves(board [][]Piece, row, col int, turn string) []string {
	return e.getSlidingMoves(board, row, col, turn, [][2]int{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}})
}

func (e *LocalEngine) getRookMoves(board [][]Piece, row, col int, turn string) []string {
	return e.getSlidingMoves(board, row, col, turn, [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}})
}

func (e *LocalEngine) getQueenMoves(board [][]Piece, row, col int, turn string) []string {
	return e.getSlidingMoves(board, row, col, turn, [][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	})
}

func (e *LocalEngine) getSlidingMoves(board [][]Piece, row, col int, turn string, directions [][2]int) []string {
	moves := []string{}

	for _, dir := range directions {
		for i := 1; i < 8; i++ {
			newRow, newCol := row+dir[0]*i, col+dir[1]*i
			if newRow < 0 || newRow >= 8 || newCol < 0 || newCol >= 8 {
				break
			}
			target := board[newRow][newCol]
			if target.Type == "" {
				moves = append(moves, e.toUCI(row, col, newRow, newCol))
			} else {
				if target.Color != turn {
					moves = append(moves, e.toUCI(row, col, newRow, newCol))
				}
				break
			}
		}
	}

	return moves
}

func (e *LocalEngine) getKingMoves(board [][]Piece, row, col int, turn string) []string {
	moves := []string{}

	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			newRow, newCol := row+dr, col+dc
			if newRow >= 0 && newRow < 8 && newCol >= 0 && newCol < 8 {
				target := board[newRow][newCol]
				if target.Type == "" || target.Color != turn {
					moves = append(moves, e.toUCI(row, col, newRow, newCol))
				}
			}
		}
	}

	return moves
}

func (e *LocalEngine) makeMove(board [][]Piece, move string) [][]Piece {
	newBoard := copyBoard(board)

	// Board: row 0 = rank 8, row 7 = rank 1
	// UCI: a1 = row 7, a8 = row 0
	fromCol := int(move[0] - 'a')
	fromRow := int('8' - move[1])
	toCol := int(move[2] - 'a')
	toRow := int('8' - move[3])

	newBoard[toRow][toCol] = newBoard[fromRow][fromCol]
	newBoard[fromRow][fromCol] = Piece{}

	// Handle pawn promotion
	if len(move) > 4 {
		promoPiece := string(move[4])
		newBoard[toRow][toCol].Type = promoPiece
	}

	return newBoard
}

func (e *LocalEngine) isInCheck(board [][]Piece, turn string) bool {
	// Find king position
	var kingRow, kingCol int
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			if board[r][c].Type == "king" && board[r][c].Color == turn {
				kingRow, kingCol = r, c
				break
			}
		}
	}

	// Check if any opponent piece can capture the king
	opponent := "black"
	if turn == "black" {
		opponent = "white"
	}

	opponentMoves := e.getAllLegalMoves(board, opponent)
	for _, move := range opponentMoves {
		toCol := int(move[2] - 'a')
		toRow := int('8' - move[3])
		if toRow == kingRow && toCol == kingCol {
			return true
		}
	}

	return false
}

func (e *LocalEngine) toUCI(fromRow, fromCol, toRow, toCol int) string {
	// Board: row 0 = rank 8, row 7 = rank 1
	// UCI: a1 = row 7, a8 = row 0
	from := string(rune('a'+fromCol)) + string(rune('8'-fromRow))
	to := string(rune('a'+toCol)) + string(rune('8'-toRow))
	return from + to
}

// Helper functions

func copyBoard(board [][]Piece) [][]Piece {
	newBoard := make([][]Piece, 8)
	for i := range newBoard {
		newBoard[i] = make([]Piece, 8)
		for j := range newBoard[i] {
			newBoard[i][j] = board[i][j]
		}
	}
	return newBoard
}

func boardToFEN(board [][]Piece, turn string) string {
	var fen strings.Builder

	// Board: row 0 = rank 8, row 7 = rank 1
	// FEN starts from rank 8 (row 0) to rank 1 (row 7)
	for row := 0; row < 8; row++ {
		empty := 0
		for col := 0; col < 8; col++ {
			piece := board[row][col]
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

	fen.WriteString(" ")
	fen.WriteString(string(turn[0]))
	fen.WriteString(" - - 0 1")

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
		char = strings.ToUpper(char)
	}
	return char
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
