import { Position, PieceType } from '../types/chess';

const WS_BASE_URL = 'ws://localhost:8080/ws';

export type WSMessageType = 'move' | 'connect' | 'disconnect' | 'game_start' | 'error' | 'opponent_move' | 'ping' | 'pong';

export interface WSMessage<T = unknown> {
  type: WSMessageType;
  payload: T;
}

export interface MovePayload {
  from: string;
  to: string;
  promotion?: string;
}

export interface GameStartPayload {
  color: 'white' | 'black';
}

export interface DisconnectPayload {
  message: string;
}

export interface OpponentMovePayload {
  from: string;
  to: string;
  promotion?: string;
  board: string[][];
  turn: 'white' | 'black';
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
}

export interface ConnectionOptions {
  gameId: string;
  onOpen?: () => void;
  onClose?: (event: CloseEvent) => void;
  onError?: (error: Event) => void;
  onGameStart?: (payload: GameStartPayload) => void;
  onOpponentMove?: (payload: OpponentMovePayload) => void;
  onDisconnect?: (payload: DisconnectPayload) => void;
}

export class WebSocketService {
  private ws: WebSocket | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 1000;
  private options: ConnectionOptions | null = null;
  private isIntentionallyClosed = false;

  connect(options: ConnectionOptions): void {
    this.options = options;
    this.isIntentionallyClosed = false;
    this.createConnection();
  }

  private createConnection(): void {
    if (!this.options) return;

    const url = `${WS_BASE_URL}?game=${this.options.gameId}`;

    try {
      this.ws = new WebSocket(url);

      this.ws.onopen = () => {
        console.log('WebSocket connected');
        this.reconnectAttempts = 0;
        this.options?.onOpen?.();
      };

      this.ws.onclose = (event) => {
        console.log('WebSocket closed:', event.code, event.reason);
        this.options?.onClose?.(event);

        // Attempt reconnection if not intentionally closed
        if (!this.isIntentionallyClosed && this.reconnectAttempts < this.maxReconnectAttempts) {
          this.reconnectAttempts++;
          console.log(`Reconnecting... Attempt ${this.reconnectAttempts}/${this.maxReconnectAttempts}`);
          setTimeout(() => this.createConnection(), this.reconnectDelay * this.reconnectAttempts);
        }
      };

      this.ws.onerror = (error) => {
        console.error('WebSocket error:', error);
        this.options?.onError?.(error);
      };

      this.ws.onmessage = (event) => {
        this.handleMessage(event.data);
      };
    } catch (error) {
      console.error('Failed to create WebSocket connection:', error);
    }
  }

  private handleMessage(data: string): void {
    try {
      const message: WSMessage = JSON.parse(data);

      switch (message.type) {
        case 'game_start':
          this.options?.onGameStart?.(message.payload as GameStartPayload);
          break;

        case 'move':
        case 'opponent_move':
          this.options?.onOpponentMove?.(message.payload as OpponentMovePayload);
          break;

        case 'disconnect':
          this.options?.onDisconnect?.(message.payload as DisconnectPayload);
          break;

        default:
          console.log('Unknown message type:', message.type);
      }
    } catch (error) {
      console.error('Failed to parse WebSocket message:', error);
    }
  }

  sendMove(from: Position, to: Position, promotion?: PieceType): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      console.error('WebSocket is not connected');
      return;
    }

    const message: WSMessage<MovePayload> = {
      type: 'move',
      payload: {
        from: this.positionToAlgebraic(from),
        to: this.positionToAlgebraic(to),
        promotion: promotion?.charAt(0),
      },
    };

    this.ws.send(JSON.stringify(message));
  }

  private positionToAlgebraic(pos: Position): string {
    const file = String.fromCharCode(97 + pos.col);
    const rank = 8 - pos.row;
    return `${file}${rank}`;
  }

  disconnect(): void {
    this.isIntentionallyClosed = true;
    if (this.ws) {
      this.ws.close(1000, 'User disconnected');
      this.ws = null;
    }
  }

  isConnected(): boolean {
    return this.ws !== null && this.ws.readyState === WebSocket.OPEN;
  }

  getConnectionState(): number {
    return this.ws?.readyState ?? WebSocket.CLOSED;
  }
}

// Singleton instance
export const wsService = new WebSocketService();

// Utility functions
export function algebraicToPosition(notation: string): Position {
  const col = notation.charCodeAt(0) - 97;
  const row = 8 - parseInt(notation[1]);
  return { row, col };
}
