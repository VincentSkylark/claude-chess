import { Position, PieceType, PieceColor, Board } from '../types/chess';

const API_BASE_URL = 'http://localhost:8080/api';

export interface CreateGameRequest {
  mode: 'ai' | 'multiplayer';
  difficulty?: 1 | 2 | 3;
  playerIp?: string;
}

export interface CreateGameResponse {
  gameId: string;
  board: string[][]; // FEN-based board from backend
  turn: 'white' | 'black';
  mode: string;
  difficulty?: number;
}

export interface MoveRequest {
  from: string; // e.g., "e2"
  to: string;   // e.g., "e4"
  promotion?: string; // "q", "r", "b", "n"
}

export interface MoveInfo {
  from: string;
  to: string;
  notation: string;
}

export interface MakeMoveResponse {
  board: string[][];
  turn: 'white' | 'black';
  fenAfterMove: string;
  fenAfterPlayerMove: string;
  fenBeforeMove: string;
  playerMove: MoveInfo | null;
  aiMove: MoveInfo | null;
  moveHistory: MoveInfo[];
  capturedPieces: {
    white: string[];
    black: string[];
  };
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  isDraw: boolean;
}

export interface UndoMoveResponse {
  board: string[][];
  turn: 'white' | 'black';
  currentFEN: string;
  moveHistory: MoveInfo[];
  capturedPieces: {
    white: string[];
    black: string[];
  };
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  isDraw: boolean;
}

export interface GameStateResponse {
  gameId: string;
  board: string[][];
  turn: 'white' | 'black';
  fen: string;
  moveHistory: MoveInfo[];
  capturedPieces: {
    white: string[];
    black: string[];
  };
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  isDraw: boolean;
  mode: string;
  difficulty?: number;
}

// Convert row/col to algebraic notation
export function positionToAlgebraic(pos: Position): string {
  const file = String.fromCharCode(97 + pos.col);
  const rank = 8 - pos.row;
  return `${file}${rank}`;
}

// Convert algebraic notation to row/col
export function algebraicToPosition(notation: string): Position {
  const col = notation.charCodeAt(0) - 97;
  const row = 8 - parseInt(notation[1]);
  return { row, col };
}

// Parse FEN string to Board
export function parseFEN(fen: string): Board {
  const board: Board = Array(8).fill(null).map(() => Array(8).fill(null));
  const pieces = fen.split(' ')[0];
  const rows = pieces.split('/');

  const pieceMap: Record<string, { type: PieceType; color: PieceColor }> = {
    'K': { type: 'king', color: 'white' },
    'Q': { type: 'queen', color: 'white' },
    'R': { type: 'rook', color: 'white' },
    'B': { type: 'bishop', color: 'white' },
    'N': { type: 'knight', color: 'white' },
    'P': { type: 'pawn', color: 'white' },
    'k': { type: 'king', color: 'black' },
    'q': { type: 'queen', color: 'black' },
    'r': { type: 'rook', color: 'black' },
    'b': { type: 'bishop', color: 'black' },
    'n': { type: 'knight', color: 'black' },
    'p': { type: 'pawn', color: 'black' },
  };

  for (let row = 0; row < 8; row++) {
    let col = 0;
    for (const char of rows[row]) {
      if (char >= '1' && char <= '8') {
        col += parseInt(char);
      } else {
        const piece = pieceMap[char];
        if (piece) {
          board[row][col] = piece;
        }
        col++;
      }
    }
  }

  return board;
}

// Parse backend board format (array of FEN rows) to Board
export function parseBackendBoard(backendBoard: string[][]): Board {
  const board: Board = Array(8).fill(null).map(() => Array(8).fill(null));

  const pieceMap: Record<string, { type: PieceType; color: PieceColor }> = {
    'K': { type: 'king', color: 'white' },
    'Q': { type: 'queen', color: 'white' },
    'R': { type: 'rook', color: 'white' },
    'B': { type: 'bishop', color: 'white' },
    'N': { type: 'knight', color: 'white' },
    'P': { type: 'pawn', color: 'white' },
    'k': { type: 'king', color: 'black' },
    'q': { type: 'queen', color: 'black' },
    'r': { type: 'rook', color: 'black' },
    'b': { type: 'bishop', color: 'black' },
    'n': { type: 'knight', color: 'black' },
    'p': { type: 'pawn', color: 'black' },
  };

  for (let row = 0; row < 8; row++) {
    for (let col = 0; col < 8; col++) {
      const char = backendBoard[row]?.[col];
      if (char && char !== '.') {
        const piece = pieceMap[char];
        if (piece) {
          board[row][col] = piece;
        }
      }
    }
  }

  return board;
}

// API functions
export async function createGame(request: CreateGameRequest): Promise<CreateGameResponse> {
  const response = await fetch(`${API_BASE_URL}/games`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to create game: ${error}`);
  }

  return response.json();
}

export async function getGame(gameId: string): Promise<GameStateResponse> {
  const response = await fetch(`${API_BASE_URL}/games/${gameId}`);

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to get game: ${error}`);
  }

  return response.json();
}

export async function makeMove(gameId: string, request: MoveRequest): Promise<MakeMoveResponse> {
  const response = await fetch(`${API_BASE_URL}/games/${gameId}/move`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to make move: ${error}`);
  }

  return response.json();
}

export async function undoMove(gameId: string): Promise<UndoMoveResponse> {
  const response = await fetch(`${API_BASE_URL}/games/${gameId}/undo`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to undo move: ${error}`);
  }

  return response.json();
}

export async function healthCheck(): Promise<boolean> {
  try {
    const response = await fetch('http://localhost:8080/health');
    return response.ok;
  } catch {
    return false;
  }
}
