import { useState, useCallback, useEffect } from 'react';
import {
  Board,
  Piece,
  PieceColor,
  PieceType,
  Position,
  Move,
  GameState,
  GameMode,
  AIDifficulty,
} from '../types/chess';
import {
  createInitialBoard,
  positionToAlgebraic,
  cloneBoard,
  getOpponentColor,
  isValidPosition,
} from '../utils/chess';

// Generate all valid moves for a piece at a given position
function generateMoves(board: Board, position: Position, color: PieceColor): Position[] {
  const piece = board[position.row][position.col];
  if (!piece || piece.color !== color) return [];

  const moves: Position[] = [];

  switch (piece.type) {
    case 'pawn':
      moves.push(...generatePawnMoves(board, position, color));
      break;
    case 'knight':
      moves.push(...generateKnightMoves(board, position, color));
      break;
    case 'bishop':
      moves.push(...generateSlidingMoves(board, position, color, [
        [-1, -1], [-1, 1], [1, -1], [1, 1]
      ]));
      break;
    case 'rook':
      moves.push(...generateSlidingMoves(board, position, color, [
        [-1, 0], [1, 0], [0, -1], [0, 1]
      ]));
      break;
    case 'queen':
      moves.push(...generateSlidingMoves(board, position, color, [
        [-1, -1], [-1, 1], [1, -1], [1, 1],
        [-1, 0], [1, 0], [0, -1], [0, 1]
      ]));
      break;
    case 'king':
      moves.push(...generateKingMoves(board, position, color));
      break;
  }

  return moves;
}

function generatePawnMoves(board: Board, position: Position, color: PieceColor): Position[] {
  const moves: Position[] = [];
  const { row, col } = position;
  const direction = color === 'white' ? -1 : 1;
  const startRow = color === 'white' ? 6 : 1;

  // Forward move
  const newRow = row + direction;
  if (isValidPosition(newRow, col) && !board[newRow][col]) {
    moves.push({ row: newRow, col });

    // Double move from starting position
    if (row === startRow) {
      const doubleRow = row + direction * 2;
      if (!board[doubleRow][col]) {
        moves.push({ row: doubleRow, col });
      }
    }
  }

  // Captures
  for (const dc of [-1, 1]) {
    const captureCol = col + dc;
    if (isValidPosition(newRow, captureCol)) {
      const targetPiece = board[newRow][captureCol];
      if (targetPiece && targetPiece.color !== color) {
        moves.push({ row: newRow, col: captureCol });
      }
    }
  }

  return moves;
}

function generateKnightMoves(board: Board, position: Position, color: PieceColor): Position[] {
  const moves: Position[] = [];
  const { row, col } = position;
  const knightMoves = [
    [-2, -1], [-2, 1], [-1, -2], [-1, 2],
    [1, -2], [1, 2], [2, -1], [2, 1]
  ];

  for (const [dr, dc] of knightMoves) {
    const newRow = row + dr;
    const newCol = col + dc;
    if (isValidPosition(newRow, newCol)) {
      const targetPiece = board[newRow][newCol];
      if (!targetPiece || targetPiece.color !== color) {
        moves.push({ row: newRow, col: newCol });
      }
    }
  }

  return moves;
}

function generateSlidingMoves(
  board: Board,
  position: Position,
  color: PieceColor,
  directions: number[][]
): Position[] {
  const moves: Position[] = [];
  const { row, col } = position;

  for (const [dr, dc] of directions) {
    let newRow = row + dr;
    let newCol = col + dc;

    while (isValidPosition(newRow, newCol)) {
      const targetPiece = board[newRow][newCol];
      if (!targetPiece) {
        moves.push({ row: newRow, col: newCol });
      } else {
        if (targetPiece.color !== color) {
          moves.push({ row: newRow, col: newCol });
        }
        break;
      }
      newRow += dr;
      newCol += dc;
    }
  }

  return moves;
}

function generateKingMoves(board: Board, position: Position, color: PieceColor): Position[] {
  const moves: Position[] = [];
  const { row, col } = position;
  const kingMoves = [
    [-1, -1], [-1, 0], [-1, 1],
    [0, -1], [0, 1],
    [1, -1], [1, 0], [1, 1]
  ];

  for (const [dr, dc] of kingMoves) {
    const newRow = row + dr;
    const newCol = col + dc;
    if (isValidPosition(newRow, newCol)) {
      const targetPiece = board[newRow][newCol];
      if (!targetPiece || targetPiece.color !== color) {
        moves.push({ row: newRow, col: newCol });
      }
    }
  }

  return moves;
}

// Check if a square is attacked by the opponent
function isSquareAttacked(board: Board, position: Position, byColor: PieceColor): boolean {
  for (let row = 0; row < 8; row++) {
    for (let col = 0; col < 8; col++) {
      const piece = board[row][col];
      if (piece && piece.color === byColor) {
        const moves = generateRawMoves(board, { row, col }, piece);
        if (moves.some(m => m.row === position.row && m.col === position.col)) {
          return true;
        }
      }
    }
  }
  return false;
}

// Generate raw moves without checking for check
function generateRawMoves(board: Board, position: Position, piece: Piece): Position[] {
  switch (piece.type) {
    case 'pawn':
      return generatePawnAttacks(board, position, piece.color);
    case 'knight':
      return generateKnightMoves(board, position, piece.color);
    case 'bishop':
      return generateSlidingMoves(board, position, piece.color, [
        [-1, -1], [-1, 1], [1, -1], [1, 1]
      ]);
    case 'rook':
      return generateSlidingMoves(board, position, piece.color, [
        [-1, 0], [1, 0], [0, -1], [0, 1]
      ]);
    case 'queen':
      return generateSlidingMoves(board, position, piece.color, [
        [-1, -1], [-1, 1], [1, -1], [1, 1],
        [-1, 0], [1, 0], [0, -1], [0, 1]
      ]);
    case 'king':
      return generateKingMoves(board, position, piece.color);
    default:
      return [];
  }
}

// Generate pawn attack squares only
function generatePawnAttacks(_board: Board, position: Position, color: PieceColor): Position[] {
  const attacks: Position[] = [];
  const { row, col } = position;
  const direction = color === 'white' ? -1 : 1;
  const newRow = row + direction;

  for (const dc of [-1, 1]) {
    const captureCol = col + dc;
    if (isValidPosition(newRow, captureCol)) {
      attacks.push({ row: newRow, col: captureCol });
    }
  }

  return attacks;
}

// Find king position
function findKing(board: Board, color: PieceColor): Position | null {
  for (let row = 0; row < 8; row++) {
    for (let col = 0; col < 8; col++) {
      const piece = board[row][col];
      if (piece && piece.type === 'king' && piece.color === color) {
        return { row, col };
      }
    }
  }
  return null;
}

// Check if a move would leave the king in check
function wouldBeInCheck(
  board: Board,
  from: Position,
  to: Position,
  color: PieceColor
): boolean {
  const newBoard = cloneBoard(board);
  newBoard[to.row][to.col] = newBoard[from.row][from.col];
  newBoard[from.row][from.col] = null;

  const kingPos = findKing(newBoard, color);
  if (!kingPos) return true;

  return isSquareAttacked(newBoard, kingPos, getOpponentColor(color));
}

// Get legal moves (excluding moves that would leave king in check)
function getLegalMoves(board: Board, position: Position): Position[] {
  const piece = board[position.row][position.col];
  if (!piece) return [];

  const pseudoLegalMoves = generateMoves(board, position, piece.color);
  return pseudoLegalMoves.filter(to =>
    !wouldBeInCheck(board, position, to, piece.color)
  );
}

// Check if the current player is in check
function isInCheck(board: Board, color: PieceColor): boolean {
  const kingPos = findKing(board, color);
  if (!kingPos) return false;
  return isSquareAttacked(board, kingPos, getOpponentColor(color));
}

// Check if the current player has any legal moves
function hasLegalMoves(board: Board, color: PieceColor): boolean {
  for (let row = 0; row < 8; row++) {
    for (let col = 0; col < 8; col++) {
      const piece = board[row][col];
      if (piece && piece.color === color) {
        const moves = getLegalMoves(board, { row, col });
        if (moves.length > 0) return true;
      }
    }
  }
  return false;
}

export interface UseGameStateReturn {
  gameState: GameState;
  selectedSquare: Position | null;
  validMoves: Position[];
  lastMove: { from: Position; to: Position } | null;
  kingInCheck: Position | null;
  viewingMoveIndex: number | null;
  viewingBoard: Board | null;
  selectSquare: (position: Position) => void;
  selectSquareDirect: (position: Position | null) => void;
  makeMove: (from: Position, to: Position, promotion?: PieceType) => boolean;
  undoMove: () => void;
  startNewGame: (mode: GameMode, difficulty?: AIDifficulty) => void;
  resetGame: () => void;
  setBoard: (board: Board) => void;
  setCurrentTurn: (turn: PieceColor) => void;
  loadGame: (state: Partial<GameState>) => void;
  viewBoardAtMove: (moveIndex: number) => void;
  returnToCurrentPosition: () => void;
}

export function useGameState(): UseGameStateReturn {
  const [gameState, setGameState] = useState<GameState>(() => ({
    board: createInitialBoard(),
    currentTurn: 'white',
    moveHistory: [],
    capturedPieces: { white: [], black: [] },
    isCheck: false,
    isCheckmate: false,
    isStalemate: false,
    gameMode: 'ai',
    aiDifficulty: 2,
  }));

  const [selectedSquare, setSelectedSquare] = useState<Position | null>(null);
  const [validMoves, setValidMoves] = useState<Position[]>([]);
  const [lastMove, setLastMove] = useState<{ from: Position; to: Position } | null>(null);
  const [viewingMoveIndex, setViewingMoveIndex] = useState<number | null>(null);
  const [viewingBoard, setViewingBoard] = useState<Board | null>(null);

  // Calculate king position if in check
  const kingInCheck = gameState.isCheck
    ? findKing(gameState.board, gameState.currentTurn)
    : null;

  // Update valid moves when selection changes
  useEffect(() => {
    if (selectedSquare) {
      const moves = getLegalMoves(gameState.board, selectedSquare);
      setValidMoves(moves);
    } else {
      setValidMoves([]);
    }
  }, [selectedSquare, gameState.board]);

  // Check for checkmate/stalemate after each move
  useEffect(() => {
    // Check if either king has been captured
    const whiteKingExists = findKing(gameState.board, 'white') !== null;
    const blackKingExists = findKing(gameState.board, 'black') !== null;

    // If a king is captured, end the game
    if (!whiteKingExists && blackKingExists) {
      setGameState(prev => ({
        ...prev,
        isCheckmate: true,
        winner: 'black',
      }));
      return;
    }
    if (whiteKingExists && !blackKingExists) {
      setGameState(prev => ({
        ...prev,
        isCheckmate: true,
        winner: 'white',
      }));
      return;
    }
    // If both kings are missing (shouldn't happen), treat as draw
    if (!whiteKingExists && !blackKingExists) {
      setGameState(prev => ({
        ...prev,
        isStalemate: true,
      }));
      return;
    }

    const check = isInCheck(gameState.board, gameState.currentTurn);
    const hasMovesLeft = hasLegalMoves(gameState.board, gameState.currentTurn);

    setGameState(prev => ({
      ...prev,
      isCheck: check,
      isCheckmate: check && !hasMovesLeft,
      isStalemate: !check && !hasMovesLeft,
    }));
  }, [gameState.board, gameState.currentTurn]);

  const selectSquare = useCallback((position: Position) => {
    const piece = gameState.board[position.row][position.col];

    if (selectedSquare) {
      // If clicking on a valid move target, make the move
      if (validMoves.some(m => m.row === position.row && m.col === position.col)) {
        makeMove(selectedSquare, position);
        setSelectedSquare(null);
        return;
      }
    }

    // Select a piece if it belongs to the current player
    if (piece && piece.color === gameState.currentTurn) {
      setSelectedSquare(position);
    } else {
      setSelectedSquare(null);
    }
  }, [gameState.board, gameState.currentTurn, selectedSquare, validMoves]);

  const selectSquareDirect = useCallback((position: Position | null) => {
    setSelectedSquare(position);
  }, []);

  const makeMove = useCallback((
    from: Position,
    to: Position,
    promotion?: PieceType
  ): boolean => {
    const piece = gameState.board[from.row][from.col];
    if (!piece || piece.color !== gameState.currentTurn) return false;

    // Verify it's a legal move
    const legalMoves = getLegalMoves(gameState.board, from);
    if (!legalMoves.some(m => m.row === to.row && m.col === to.col)) {
      return false;
    }

    const newBoard = cloneBoard(gameState.board);
    const capturedPiece = newBoard[to.row][to.col];

    // Handle pawn promotion
    let promotedPiece = piece;
    if (piece.type === 'pawn' && (to.row === 0 || to.row === 7)) {
      promotedPiece = {
        type: promotion || 'queen',
        color: piece.color,
      };
    }

    // Make the move
    newBoard[to.row][to.col] = promotedPiece;
    newBoard[from.row][from.col] = null;

    // Create move record
    const move: Move = {
      from,
      to,
      piece,
      captured: capturedPiece || undefined,
      promotion: promotion,
      notation: `${positionToAlgebraic(from)}${positionToAlgebraic(to)}`,
    };

    // Update state
    setGameState(prev => ({
      ...prev,
      board: newBoard,
      currentTurn: getOpponentColor(prev.currentTurn),
      moveHistory: [...prev.moveHistory, move],
      capturedPieces: capturedPiece
        ? {
            ...prev.capturedPieces,
            [capturedPiece.color]: [...prev.capturedPieces[capturedPiece.color], capturedPiece],
          }
        : prev.capturedPieces,
    }));

    setLastMove({ from, to });
    setSelectedSquare(null);

    return true;
  }, [gameState]);

  const startNewGame = useCallback((mode: GameMode, difficulty?: AIDifficulty) => {
    setGameState({
      board: createInitialBoard(),
      currentTurn: 'white',
      moveHistory: [],
      capturedPieces: { white: [], black: [] },
      isCheck: false,
      isCheckmate: false,
      isStalemate: false,
      gameMode: mode,
      aiDifficulty: difficulty,
    });
    setSelectedSquare(null);
    setValidMoves([]);
    setLastMove(null);
  }, []);

  const resetGame = useCallback(() => {
    startNewGame(gameState.gameMode, gameState.aiDifficulty);
  }, [gameState.gameMode, gameState.aiDifficulty, startNewGame]);

  const setBoard = useCallback((board: Board) => {
    setGameState(prev => ({ ...prev, board }));
  }, []);

  const setCurrentTurn = useCallback((turn: PieceColor) => {
    setGameState(prev => ({ ...prev, currentTurn: turn }));
  }, []);

  const loadGame = useCallback((state: Partial<GameState>) => {
    setGameState(prev => ({ ...prev, ...state }));
    setSelectedSquare(null);
    setValidMoves([]);
  }, []);

  const undoMove = useCallback(() => {
    if (gameState.moveHistory.length === 0) return;

    // For AI games, undo 2 moves (player + AI)
    const movesToUndo = gameState.gameMode === 'ai' ? 2 : 1;
    const actualMovesToUndo = Math.min(movesToUndo, gameState.moveHistory.length);
    const newMoveHistory = gameState.moveHistory.slice(0, -actualMovesToUndo);

    // Rebuild board state from remaining moves
    let newBoard = createInitialBoard();
    const newCapturedPieces = { white: [] as Piece[], black: [] as Piece[] };

    for (const move of newMoveHistory) {
      const capturedPiece = newBoard[move.to.row][move.to.col];
      if (capturedPiece) {
        newCapturedPieces[capturedPiece.color].push(capturedPiece);
      }

      // Apply the move
      let pieceToMove = newBoard[move.from.row][move.from.col];
      if (move.promotion && pieceToMove) {
        pieceToMove = { type: move.promotion, color: pieceToMove.color };
      }
      newBoard[move.to.row][move.to.col] = pieceToMove;
      newBoard[move.from.row][move.from.col] = null;
    }

    // Determine whose turn it is
    const newTurn = newMoveHistory.length % 2 === 0 ? 'white' : 'black';

    // Update last move
    const newLastMove = newMoveHistory.length > 0
      ? {
          from: newMoveHistory[newMoveHistory.length - 1].from,
          to: newMoveHistory[newMoveHistory.length - 1].to,
        }
      : null;

    setGameState(prev => ({
      ...prev,
      board: newBoard,
      currentTurn: newTurn,
      moveHistory: newMoveHistory,
      capturedPieces: newCapturedPieces,
      isCheckmate: false,
      isStalemate: false,
    }));

    setLastMove(newLastMove);
    setSelectedSquare(null);
    setViewingMoveIndex(null);
    setViewingBoard(null);
  }, [gameState]);

  const viewBoardAtMove = useCallback((moveIndex: number) => {
    if (moveIndex < 0 || moveIndex >= gameState.moveHistory.length) return;

    // Reconstruct board state up to this move
    let board = createInitialBoard();

    for (let i = 0; i <= moveIndex; i++) {
      const move = gameState.moveHistory[i];
      const piece = board[move.from.row][move.from.col];

      if (piece) {
        // Handle promotion
        let pieceToPlace = piece;
        if (move.promotion) {
          pieceToPlace = { type: move.promotion, color: piece.color };
        }

        board[move.to.row][move.to.col] = pieceToPlace;
        board[move.from.row][move.from.col] = null;
      }
    }

    setViewingMoveIndex(moveIndex);
    setViewingBoard(board);
    setSelectedSquare(null);
    setValidMoves([]);
  }, [gameState.moveHistory]);

  const returnToCurrentPosition = useCallback(() => {
    setViewingMoveIndex(null);
    setViewingBoard(null);
  }, []);

  return {
    gameState,
    selectedSquare,
    validMoves,
    lastMove,
    kingInCheck,
    viewingMoveIndex,
    viewingBoard,
    selectSquare,
    selectSquareDirect,
    makeMove,
    undoMove,
    startNewGame,
    resetGame,
    setBoard,
    setCurrentTurn,
    loadGame,
    viewBoardAtMove,
    returnToCurrentPosition,
  };
}

export default useGameState;
