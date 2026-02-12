import { useState, useCallback, useEffect } from 'react';
import {
  Board,
  Piece,
  PieceColor,
  PieceType,
  Position,
  Move,
} from '../types/chess';
import {
  wsService,
  algebraicToPosition,
  GameStartPayload,
  OpponentMovePayload,
  DisconnectPayload,
} from '../services/websocket';
import { createInitialBoard } from '../utils/chess';
import { parseBackendBoard } from '../services/api';

interface MultiplayerGameState {
  gameId: string | null;
  board: Board;
  currentTurn: 'white' | 'black';
  playerColor: 'white' | 'black' | null;
  moveHistory: Move[];
  capturedPieces: {
    white: Piece[];
    black: Piece[];
  };
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  isConnected: boolean;
  isConnecting: boolean;
  isWaitingForOpponent: boolean;
  opponentDisconnected: boolean;
  connectionError: string | null;
}

interface UseMultiplayerGameReturn {
  gameState: MultiplayerGameState;
  validMoves: Position[];
  selectedSquare: Position | null;
  lastMove: { from: Position; to: Position } | null;
  kingInCheck: Position | null;
  selectSquare: (position: Position) => void;
  makeMove: (from: Position, to: Position, promotion?: PieceType) => void;
  startGame: (gameId: string, isHost: boolean) => void;
  disconnect: () => void;
  isMyTurn: boolean;
}

// Get legal moves for a piece at a given position
function getLegalMovesForPosition(board: Board, position: Position, color: PieceColor): Position[] {
  const piece = board[position.row][position.col];
  if (!piece || piece.color !== color) return [];

  const moves: Position[] = [];
  const { row, col } = position;

  switch (piece.type) {
    case 'pawn':
      const direction = color === 'white' ? -1 : 1;
      const startRow = color === 'white' ? 6 : 1;
      const newRow = row + direction;

      if (newRow >= 0 && newRow < 8 && !board[newRow][col]) {
        moves.push({ row: newRow, col });
        if (row === startRow) {
          const doubleRow = row + direction * 2;
          if (!board[doubleRow][col]) {
            moves.push({ row: doubleRow, col });
          }
        }
      }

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
    case 'rook':
    case 'queen':
      const directions: number[][] = [];
      if (piece.type === 'bishop' || piece.type === 'queen') {
        directions.push([-1, -1], [-1, 1], [1, -1], [1, 1]);
      }
      if (piece.type === 'rook' || piece.type === 'queen') {
        directions.push([-1, 0], [1, 0], [0, -1], [0, 1]);
      }
      for (const [dr, dc] of directions) {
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

export function useMultiplayerGame(): UseMultiplayerGameReturn {
  const [gameState, setGameState] = useState<MultiplayerGameState>({
    gameId: null,
    board: createInitialBoard(),
    currentTurn: 'white',
    playerColor: null,
    moveHistory: [],
    capturedPieces: { white: [], black: [] },
    isCheck: false,
    isCheckmate: false,
    isStalemate: false,
    isConnected: false,
    isConnecting: false,
    isWaitingForOpponent: true,
    opponentDisconnected: false,
    connectionError: null,
  });

  const [selectedSquare, setSelectedSquare] = useState<Position | null>(null);
  const [validMoves, setValidMoves] = useState<Position[]>([]);
  const [lastMove, setLastMove] = useState<{ from: Position; to: Position } | null>(null);

  // Find king position for check highlight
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

  const kingInCheck = gameState.isCheck && gameState.playerColor
    ? findKing(gameState.board, gameState.playerColor)
    : null;

  const isMyTurn = gameState.playerColor === gameState.currentTurn;

  // Update valid moves when selection changes
  useEffect(() => {
    if (selectedSquare && gameState.playerColor && isMyTurn) {
      const moves = getLegalMovesForPosition(gameState.board, selectedSquare, gameState.playerColor);
      setValidMoves(moves);
    } else {
      setValidMoves([]);
    }
  }, [selectedSquare, gameState.board, gameState.playerColor, isMyTurn]);

  const selectSquare = useCallback((position: Position) => {
    if (!isMyTurn || gameState.isCheckmate || gameState.isStalemate) return;

    const piece = gameState.board[position.row][position.col];

    if (selectedSquare) {
      // Check if clicking on a valid move
      if (validMoves.some(m => m.row === position.row && m.col === position.col)) {
        makeMove(selectedSquare, position);
        setSelectedSquare(null);
        return;
      }
    }

    // Select a new piece
    if (piece && piece.color === gameState.playerColor) {
      setSelectedSquare(position);
    } else {
      setSelectedSquare(null);
    }
  }, [gameState, selectedSquare, validMoves, isMyTurn]);

  const makeMove = useCallback((from: Position, to: Position, promotion?: PieceType) => {
    if (!isMyTurn || !gameState.isConnected) return;

    // Send move via WebSocket
    wsService.sendMove(from, to, promotion);

    // Optimistically update local state
    const piece = gameState.board[from.row][from.col];
    if (piece) {
      const newBoard = gameState.board.map(row => [...row]);
      newBoard[to.row][to.col] = piece;
      newBoard[from.row][from.col] = null;

      setGameState(prev => ({
        ...prev,
        board: newBoard,
        currentTurn: prev.currentTurn === 'white' ? 'black' : 'white',
      }));

      setLastMove({ from, to });
    }

    setSelectedSquare(null);
  }, [gameState, isMyTurn]);

  const handleGameStart = useCallback((payload: GameStartPayload) => {
    setGameState(prev => ({
      ...prev,
      playerColor: payload.color,
      isWaitingForOpponent: false,
    }));
  }, []);

  const handleOpponentMove = useCallback((payload: OpponentMovePayload) => {
    const newBoard = parseBackendBoard(payload.board);
    const fromPos = algebraicToPosition(payload.from);
    const toPos = algebraicToPosition(payload.to);

    setGameState(prev => ({
      ...prev,
      board: newBoard,
      currentTurn: payload.turn,
      isCheck: payload.isCheck,
      isCheckmate: payload.isCheckmate,
      isStalemate: payload.isStalemate,
    }));

    setLastMove({ from: fromPos, to: toPos });
    setSelectedSquare(null);
  }, []);

  const handleDisconnect = useCallback((payload: DisconnectPayload) => {
    setGameState(prev => ({
      ...prev,
      opponentDisconnected: true,
      connectionError: payload.message,
    }));
  }, []);

  const startGame = useCallback((gameId: string, _isHost: boolean) => {
    setGameState(prev => ({
      ...prev,
      gameId,
      isConnecting: true,
      isWaitingForOpponent: true,
      opponentDisconnected: false,
      connectionError: null,
    }));

    wsService.connect({
      gameId,
      onOpen: () => {
        setGameState(prev => ({
          ...prev,
          isConnected: true,
          isConnecting: false,
        }));
      },
      onClose: () => {
        setGameState(prev => ({
          ...prev,
          isConnected: false,
          isConnecting: false,
        }));
      },
      onError: () => {
        setGameState(prev => ({
          ...prev,
          connectionError: 'Failed to connect to server',
          isConnecting: false,
        }));
      },
      onGameStart: handleGameStart,
      onOpponentMove: handleOpponentMove,
      onDisconnect: handleDisconnect,
    });
  }, [handleGameStart, handleOpponentMove, handleDisconnect]);

  const disconnect = useCallback(() => {
    wsService.disconnect();
    setGameState(prev => ({
      ...prev,
      isConnected: false,
      gameId: null,
    }));
  }, []);

  // Cleanup on unmount
  useEffect(() => {
    return () => {
      wsService.disconnect();
    };
  }, []);

  return {
    gameState,
    validMoves,
    selectedSquare,
    lastMove,
    kingInCheck,
    selectSquare,
    makeMove,
    startGame,
    disconnect,
    isMyTurn,
  };
}

export default useMultiplayerGame;
