import { PieceColor, Piece } from '../../types/chess';
import { getPieceSymbol } from '../../utils/chess';

interface GameInfoProps {
  currentTurn: PieceColor;
  isCheck: boolean;
  isCheckmate: boolean;
  isStalemate: boolean;
  capturedPieces: {
    white: Piece[];
    black: Piece[];
  };
  winner?: PieceColor;
  onUndo?: () => void;
  canUndo?: boolean;
}

export function GameInfo({
  currentTurn,
  isCheck,
  isCheckmate,
  isStalemate,
  capturedPieces,
  winner,
  onUndo,
  canUndo = false,
}: GameInfoProps) {
  const renderCapturedPieces = (pieces: Piece[]) => {
    const pieceOrder: Record<string, number> = { queen: 0, rook: 1, bishop: 2, knight: 3, pawn: 4, king: 5 };
    const sorted = [...pieces].sort((a, b) => (pieceOrder[a.type] ?? 5) - (pieceOrder[b.type] ?? 5));

    return sorted.map((piece, index) => (
      <span key={index} className="text-lg">
        {getPieceSymbol(piece)}
      </span>
    ));
  };

  const getStatusMessage = () => {
    if (isCheckmate) {
      const winnerName = winner || (currentTurn === 'white' ? 'black' : 'white');
      return (
        <span className="text-red-400 font-bold animate-pulse">
          Checkmate! {winnerName.charAt(0).toUpperCase() + winnerName.slice(1)} wins!
        </span>
      );
    }
    if (isStalemate) {
      return <span className="text-yellow-400 font-bold">Stalemate! It's a draw!</span>;
    }
    if (isCheck) {
      return <span className="text-red-400 font-bold animate-pulse">Check!</span>;
    }
    return null;
  };

  return (
    <div className="bg-gray-800 rounded-lg p-4 shadow-lg min-w-[250px]">
      {/* Turn Indicator */}
      <div className="mb-4">
        <h3 className="text-gray-400 text-sm mb-1">Current Turn</h3>
        <div className="flex items-center gap-2">
          <div
            className={`w-6 h-6 rounded-full border-2 ${
              currentTurn === 'white'
                ? 'bg-white border-gray-300'
                : 'bg-gray-900 border-gray-600'
            }`}
          />
          <span className="text-lg font-semibold capitalize">{currentTurn}</span>
        </div>
      </div>

      {/* Status */}
      <div className="mb-4">
        <h3 className="text-gray-400 text-sm mb-1">Status</h3>
        <div className="text-lg">
          {getStatusMessage() || (
            <span className="text-green-400">Game in progress</span>
          )}
        </div>
      </div>

      {/* Captured Pieces */}
      <div className="mb-4">
        <h3 className="text-gray-400 text-sm mb-2">Captured Pieces</h3>

        <div className="space-y-2">
          <div className="flex items-center gap-2">
            <span className="text-sm text-gray-400 w-16">White:</span>
            <div className="flex flex-wrap gap-0.5 min-h-[28px] bg-gray-900/50 rounded p-1">
              {capturedPieces.white.length > 0 ? (
                renderCapturedPieces(capturedPieces.white)
              ) : (
                <span className="text-gray-600 text-sm">None</span>
              )}
            </div>
          </div>

          <div className="flex items-center gap-2">
            <span className="text-sm text-gray-400 w-16">Black:</span>
            <div className="flex flex-wrap gap-0.5 min-h-[28px] bg-gray-900/50 rounded p-1">
              {capturedPieces.black.length > 0 ? (
                renderCapturedPieces(capturedPieces.black)
              ) : (
                <span className="text-gray-600 text-sm">None</span>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Undo Button */}
      {onUndo && (
        <button
          onClick={onUndo}
          disabled={!canUndo}
          className={`
            w-full py-2 px-4 rounded font-semibold transition
            ${canUndo
              ? 'bg-blue-600 hover:bg-blue-700 text-white'
              : 'bg-gray-700 text-gray-500 cursor-not-allowed'
            }
          `}
        >
          Undo Move
        </button>
      )}
    </div>
  );
}

export default GameInfo;
