import { useState, useCallback, useEffect } from 'react';
import {
  Board,
  Piece,
  PieceColor,
  PieceType,
  Position,
  Move,
  AIDifficulty,
} from '../types/chess';
import {
  createGame,
  makeMove as apiMakeMove,
  undoMove as apiUndoMove,
  parseBackendBoard,
  positionToAlgebraic,
  algebraicToPosition,
} from '../services/api';
import { createInitialBoard } from '../utils/chess';

interface AIGameState {
  gameId: string | null;
  board: Board;
  currentTurn: 'white' | 'black';
  moveHistory: Move[];
  capturedPieces: {
    white: Piece[];
    black: Piece[];
  };
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  isDraw: boolean;
  difficulty: AIDifficulty;
  playerColor: PieceColor;
  isAIThinking: boolean;
  isInitialized: boolean;
  lastAIMove: { from: Position; to: Position } | null;
}

interface UseAIGameReturn {
  gameState: AIGameState;
  validMoves: Position[];
  selectedSquare: Position | null;
  lastMove: { from: Position; to: Position } | null;
  kingInCheck: Position | null;
  selectSquare: (position: Position) => void;
  makeMove: (from: Position, to: Position, promotion?: PieceType) => Promise<boolean>;
  undoMove: () => Promise<void>;
  startNewGame: (difficulty: AIDifficulty, playerColor?: PieceColor) => Promise<void>;
  selectSquareDirect: (position: Position | null) => void;
}

// Parse piece string from backend (e.g., "P", "p", "K", "k")
function parsePieceString(pieceStr: string): Piece | null {
  if (!pieceStr || pieceStr === '.') return null;

  const isWhite = pieceStr === pieceStr.toUpperCase();
  const color: PieceColor = isWhite ? 'white' : 'black';

  const pieceTypes: Record<string, PieceType> = {
    'K': 'king',
    'Q': 'queen',
    'R': 'rook',
    'B': 'bishop',
    'N': 'knight',
    'P': 'pawn',
  };

  const type = pieceTypes[pieceStr.toUpperCase()];
  return type ? { type, color } : null;
}

// Backend captured piece format (object or string)
type BackendCapturedPiece = { type: string; color: string } | string;

// Convert captured pieces from backend format (handles both object and string formats)
function parseCapturedPieces(pieces: BackendCapturedPiece[]): Piece[] {
  return pieces
    .map(p => {
      // Handle object format { type: "knight", color: "white" }
      if (typeof p === 'object' && p !== null) {
        if (p.type && p.color) {
          return { type: p.type as PieceType, color: p.color as PieceColor };
        }
        return null;
      }
      // Handle string format "P", "p", etc.
      if (typeof p === 'string') {
        return parsePieceString(p);
      }
      return null;
    })
    .filter((p): p is Piece => p !== null);
}

// Convert move history from backend format
function parseMoveHistory(moves: { from: string; to: string; notation: string }[]): Move[] {
  return moves.map((m, index) => {
    const from = algebraicToPosition(m.from);
    const to = algebraicToPosition(m.to);

    // Parse the notation to extract piece info
    // This is simplified - actual notation parsing would be more complex
    return {
      from,
      to,
      piece: { type: 'pawn', color: index % 2 === 0 ? 'white' : 'black' }, // Simplified
      notation: m.notation,
    };
  });
}

// Get legal moves for a piece at a given position (local calculation)
function getLegalMovesForPosition(board: Board, position: Position): Position[] {
  const piece = board[position.row][position.col];
  if (!piece) return [];

  const moves: Position[] = [];
  const { row, col } = position;
  const color = piece.color;

  switch (piece.type) {
    case 'pawn':
      // Pawn moves
      const direction = color === 'white' ? -1 : 1;
      const startRow = color === 'white' ? 6 : 1;

      // Forward move
      const newRow = row + direction;
      if (newRow >= 0 && newRow < 8 && !board[newRow][col]) {
        moves.push({ row: newRow, col });

        // Double move from start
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
        if (newRow >= 0 && newRow < 8 && captureCol >= 0 && captureCol < 8) {
          const targetPiece = board[newRow][captureCol];
          if (targetPiece && targetPiece.color !== color) {
            moves.push({ row: newRow, col: captureCol });
          }
        }
      }
      break;

    case 'knight':
      const knightMoves = [
        [-2, -1], [-2, 1], [-1, -2], [-1, 2],
        [1, -2], [1, 2], [2, -1], [2, 1]
      ];
      for (const [dr, dc] of knightMoves) {
        const nr = row + dr;
        const nc = col + dc;
        if (nr >= 0 && nr < 8 && nc >= 0 && nc < 8) {
          const targetPiece = board[nr][nc];
          if (!targetPiece || targetPiece.color !== color) {
            moves.push({ row: nr, col: nc });
          }
        }
      }
      break;

    case 'bishop':
      // Diagonal moves
      for (const [dr, dc] of [[-1, -1], [-1, 1], [1, -1], [1, 1]]) {
        let nr = row + dr;
        let nc = col + dc;
        while (nr >= 0 && nr < 8 && nc >= 0 && nc < 8) {
          const targetPiece = board[nr][nc];
          if (!targetPiece) {
            moves.push({ row: nr, col: nc });
          } else {
            if (targetPiece.color !== color) {
              moves.push({ row: nr, col: nc });
            }
            break;
          }
          nr += dr;
          nc += dc;
        }
      }
      break;

    case 'rook':
      // Straight moves
      for (const [dr, dc] of [[-1, 0], [1, 0], [0, -1], [0, 1]]) {
        let nr = row + dr;
        let nc = col + dc;
        while (nr >= 0 && nr < 8 && nc >= 0 && nc < 8) {
          const targetPiece = board[nr][nc];
          if (!targetPiece) {
            moves.push({ row: nr, col: nc });
          } else {
            if (targetPiece.color !== color) {
              moves.push({ row: nr, col: nc });
            }
            break;
          }
          nr += dr;
          nc += dc;
        }
      }
      break;

    case 'queen':
      // All directions
      for (const [dr, dc] of [[-1, -1], [-1, 1], [1, -1], [1, 1], [-1, 0], [1, 0], [0, -1], [0, 1]]) {
        let nr = row + dr;
        let nc = col + dc;
        while (nr >= 0 && nr < 8 && nc >= 0 && nc < 8) {
          const targetPiece = board[nr][nc];
          if (!targetPiece) {
            moves.push({ row: nr, col: nc });
          } else {
            if (targetPiece.color !== color) {
              moves.push({ row: nr, col: nc });
            }
            break;
          }
          nr += dr;
          nc += dc;
        }
      }
      break;

    case 'king':
      // One square in all directions
      for (const [dr, dc] of [[-1, -1], [-1, 0], [-1, 1], [0, -1], [0, 1], [1, -1], [1, 0], [1, 1]]) {
        const nr = row + dr;
        const nc = col + dc;
        if (nr >= 0 && nr < 8 && nc >= 0 && nc < 8) {
          const targetPiece = board[nr][nc];
          if (!targetPiece || targetPiece.color !== color) {
            moves.push({ row: nr, col: nc });
          }
        }
      }
      break;
  }

  return moves;
}

export function useAIGame(): UseAIGameReturn {
  const [gameState, setGameState] = useState<AIGameState>({
    gameId: null,
    board: createInitialBoard(),
    currentTurn: 'white',
    moveHistory: [],
    capturedPieces: { white: [], black: [] },
    isCheck: false,
    isCheckmate: false,
    isStalemate: false,
    isDraw: false,
    difficulty: 2,
    playerColor: 'white',
    isAIThinking: false,
    isInitialized: false,
    lastAIMove: null,
  });

  const [selectedSquare, setSelectedSquare] = useState<Position | null>(null);
  const [validMoves, setValidMoves] = useState<Position[]>([]);
  const [lastMove, setLastMove] = useState<{ from: Position; to: Position } | null>(null);

  // Find king position
  const findKing = useCallback((board: Board, color: PieceColor): Position | null => {
    for (let row = 0; row < 8; row++) {
      for (let col = 0; col < 8; col++) {
        const piece = board[row][col];
        if (piece && piece.type === 'king' && piece.color === color) {
          return { row, col };
        }
      }
    }
    return null;
  }, []);

  // King in check position
  const kingInCheck = gameState.isCheck
    ? findKing(gameState.board, gameState.currentTurn)
    : null;

  // Update valid moves when selection changes
  useEffect(() => {
    if (selectedSquare && !gameState.isAIThinking) {
      const piece = gameState.board[selectedSquare.row][selectedSquare.col];
      if (piece && piece.color === gameState.currentTurn) {
        const moves = getLegalMovesForPosition(gameState.board, selectedSquare);
        setValidMoves(moves);
      } else {
        setValidMoves([]);
      }
    } else {
      setValidMoves([]);
    }
  }, [selectedSquare, gameState.board, gameState.currentTurn, gameState.isAIThinking]);

  const selectSquare = useCallback((position: Position) => {
    if (gameState.isAIThinking || gameState.isCheckmate || gameState.isStalemate) return;

    // Only allow player to move on their turn
    if (gameState.currentTurn !== gameState.playerColor) return;

    const piece = gameState.board[position.row][position.col];

    if (selectedSquare) {
      // Check if clicking on a valid move
      if (validMoves.some(m => m.row === position.row && m.col === position.col)) {
        // Make the move
        makeMove(selectedSquare, position);
        setSelectedSquare(null);
        return;
      }
    }

    // Select a new piece
    if (piece && piece.color === gameState.currentTurn) {
      setSelectedSquare(position);
    } else {
      setSelectedSquare(null);
    }
  }, [gameState, selectedSquare, validMoves]);

  const selectSquareDirect = useCallback((position: Position | null) => {
    setSelectedSquare(position);
  }, []);

  const makeMove = useCallback(async (
    from: Position,
    to: Position,
    promotion?: PieceType
  ): Promise<boolean> => {
    if (!gameState.gameId || gameState.isAIThinking) return false;

    // Only allow player to move on their turn
    if (gameState.currentTurn !== gameState.playerColor) return false;

    const piece = gameState.board[from.row][from.col];
    if (!piece || piece.color !== gameState.currentTurn) return false;

    // Set AI thinking state
    setGameState(prev => ({ ...prev, isAIThinking: true }));

    try {
      const fromStr = positionToAlgebraic(from);
      const toStr = positionToAlgebraic(to);
      const promotionStr = promotion ? promotion.charAt(0) : '';

      const response = await apiMakeMove(gameState.gameId!, {
        from: fromStr,
        to: toStr,
        promotion: promotionStr,
      });

      // Update state with response
      const newBoard = parseBackendBoard(response.board);
      const newMoveHistory = parseMoveHistory(response.moveHistory);

      // Find AI move for animation
      let aiMovePos: { from: Position; to: Position } | null = null;
      if (response.aiMove) {
        aiMovePos = {
          from: algebraicToPosition(response.aiMove.from),
          to: algebraicToPosition(response.aiMove.to),
        };
      }

      setGameState(prev => ({
        ...prev,
        board: newBoard,
        currentTurn: response.turn,
        moveHistory: newMoveHistory,
        capturedPieces: {
          white: parseCapturedPieces(response.captured?.white || []),
          black: parseCapturedPieces(response.captured?.black || []),
        },
        isCheck: response.isCheck,
        isCheckmate: response.isCheckmate,
        isStalemate: response.isStalemate,
        isDraw: response.isDraw,
        isAIThinking: false,
        lastAIMove: aiMovePos,
      }));

      // Set last move for highlighting
      if (response.aiMove) {
        setLastMove({
          from: algebraicToPosition(response.aiMove.from),
          to: algebraicToPosition(response.aiMove.to),
        });
      } else if (response.playerMove) {
        setLastMove({
          from: algebraicToPosition(response.playerMove.from),
          to: algebraicToPosition(response.playerMove.to),
        });
      }

      setSelectedSquare(null);
      return true;
    } catch (error) {
      console.error('Failed to make move:', error);
      setGameState(prev => ({ ...prev, isAIThinking: false }));
      return false;
    }
  }, [gameState]);

  const undoMove = useCallback(async (): Promise<void> => {
    if (!gameState.gameId || gameState.moveHistory.length === 0) return;

    try {
      const response = await apiUndoMove(gameState.gameId!);

      const newBoard = parseBackendBoard(response.board);
      const newMoveHistory = parseMoveHistory(response.moveHistory);

      setGameState(prev => ({
        ...prev,
        board: newBoard,
        currentTurn: response.turn,
        moveHistory: newMoveHistory,
        capturedPieces: {
          white: parseCapturedPieces(response.captured?.white || []),
          black: parseCapturedPieces(response.captured?.black || []),
        },
        isCheck: response.isCheck,
        isCheckmate: response.isCheckmate,
        isStalemate: response.isStalemate,
        isDraw: response.isDraw,
        lastAIMove: null,
      }));

      // Update last move highlight
      if (newMoveHistory.length > 0) {
        const lastEntry = newMoveHistory[newMoveHistory.length - 1];
        setLastMove({ from: lastEntry.from, to: lastEntry.to });
      } else {
        setLastMove(null);
      }

      setSelectedSquare(null);
    } catch (error) {
      console.error('Failed to undo move:', error);
    }
  }, [gameState.gameId, gameState.moveHistory.length]);

  const startNewGame = useCallback(async (difficulty: AIDifficulty, playerColor: PieceColor = 'white'): Promise<void> => {
    try {
      const response = await createGame({
        mode: 'ai',
        difficulty,
        playerSide: playerColor,
      });

      const newBoard = parseBackendBoard(response.board);

      // Check if AI made an initial move (when player picks black)
      let aiMovePos: { from: Position; to: Position } | null = null;
      let moveHistory: Move[] = [];
      if (response.aiMove) {
        aiMovePos = {
          from: algebraicToPosition(response.aiMove.from),
          to: algebraicToPosition(response.aiMove.to),
        };
        if (response.moveHistory) {
          moveHistory = parseMoveHistory(response.moveHistory);
        }
      }

      setGameState({
        gameId: response.gameId,
        board: newBoard,
        currentTurn: response.turn || 'white',
        moveHistory,
        capturedPieces: { white: [], black: [] },
        isCheck: false,
        isCheckmate: false,
        isStalemate: false,
        isDraw: false,
        difficulty,
        playerColor,
        isAIThinking: false,
        isInitialized: true,
        lastAIMove: aiMovePos,
      });

      // Set last move highlight for AI's initial move
      if (aiMovePos) {
        setLastMove(aiMovePos);
      } else {
        setLastMove(null);
      }

      setSelectedSquare(null);
      setValidMoves([]);
    } catch (error) {
      console.error('Failed to start new game:', error);
      // Fallback to local game
      setGameState({
        gameId: null,
        board: createInitialBoard(),
        currentTurn: 'white',
        moveHistory: [],
        capturedPieces: { white: [], black: [] },
        isCheck: false,
        isCheckmate: false,
        isStalemate: false,
        isDraw: false,
        difficulty,
        playerColor,
        isAIThinking: false,
        isInitialized: false,
        lastAIMove: null,
      });
    }
  }, []);

  return {
    gameState,
    validMoves,
    selectedSquare,
    lastMove,
    kingInCheck,
    selectSquare,
    makeMove,
    undoMove,
    startNewGame,
    selectSquareDirect,
  };
}

export default useAIGame;
