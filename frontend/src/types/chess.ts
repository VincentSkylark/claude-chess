// Chess piece types
export type PieceType = 'king' | 'queen' | 'rook' | 'bishop' | 'knight' | 'pawn';
export type PieceColor = 'white' | 'black';

export interface Piece {
  type: PieceType;
  color: PieceColor;
}

export interface Position {
  row: number; // 0-7 (0 = rank 1, 7 = rank 8)
  col: number; // 0-7 (0 = a-file, 7 = h-file)
}

export interface Square {
  position: Position;
  piece: Piece | null;
}

export type Board = (Piece | null)[][];

export interface Move {
  from: Position;
  to: Position;
  piece: Piece;
  captured?: Piece;
  promotion?: PieceType;
  isCastling?: 'kingside' | 'queenside';
  isEnPassant?: boolean;
  notation: string;
}

export type GameMode = 'ai' | 'multiplayer';
export type AIDifficulty = 1 | 2 | 3;

export interface GameState {
  board: Board;
  currentTurn: PieceColor;
  moveHistory: Move[];
  capturedPieces: {
    white: Piece[];
    black: Piece[];
  };
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  gameMode: GameMode;
  aiDifficulty?: AIDifficulty;
  winner?: PieceColor;
}

export interface MultiplayerState {
  isHost: boolean;
  hostIP?: string;
  isConnected: boolean;
  opponentColor?: PieceColor;
}

// WebSocket message types
export interface WSMessage {
  type: 'move' | 'connect' | 'disconnect' | 'game_start' | 'error';
  payload: unknown;
}

export interface MoveMessage {
  type: 'move';
  payload: {
    from: Position;
    to: Position;
    promotion?: PieceType;
  };
}

export interface ConnectMessage {
  type: 'connect';
  payload: {
    gameId: string;
  };
}
