import { Move } from '../../types/chess';
import { getPieceNotation } from '../../utils/chess';

interface MoveHistoryProps {
  moves: Move[];
  currentMoveIndex: number;
  viewingMoveIndex?: number;
  onMoveClick?: (index: number) => void;
  onReturnToCurrent?: () => void;
}

export function MoveHistory({
  moves,
  currentMoveIndex,
  viewingMoveIndex,
  onMoveClick,
  onReturnToCurrent,
}: MoveHistoryProps) {
  const movePairs: Array<{ moveNumber: number; white?: Move; black?: Move }> = [];

  for (let i = 0; i < moves.length; i += 2) {
    movePairs.push({
      moveNumber: Math.floor(i / 2) + 1,
      white: moves[i],
      black: moves[i + 1],
    });
  }

  const formatMove = (move: Move): string => {
    const pieceSymbol = getPieceNotation(move.piece.type);
    let notation = pieceSymbol + move.notation;

    if (move.captured && !notation.includes('x')) {
      notation = pieceSymbol + 'x' + move.notation;
    }

    if (move.promotion) {
      notation += '=' + getPieceNotation(move.promotion);
    }

    if (move.isCastling === 'kingside') {
      notation = 'O-O';
    } else if (move.isCastling === 'queenside') {
      notation = 'O-O-O';
    }

    return notation;
  };

  const isViewingHistory = viewingMoveIndex !== undefined && viewingMoveIndex !== currentMoveIndex;

  if (moves.length === 0) {
    return (
      <div className="bg-gray-800 rounded-lg p-4 shadow-lg">
        <h3 className="text-lg font-semibold mb-3 text-gray-400">Move History</h3>
        <p className="text-gray-500 text-sm">No moves yet</p>
      </div>
    );
  }

  return (
    <div className="bg-gray-800 rounded-lg p-4 shadow-lg">
      <div className="flex items-center justify-between mb-3">
        <h3 className="text-lg font-semibold text-gray-400">Move History</h3>
        {isViewingHistory && (
          <button
            onClick={onReturnToCurrent}
            className="text-xs px-2 py-1 bg-blue-600 hover:bg-blue-700 rounded transition flex items-center gap-1"
          >
            <svg className="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 7l5 5m0 0l-5 5m5-5H6" />
            </svg>
            Current
          </button>
        )}
      </div>

      {isViewingHistory && (
        <div className="mb-2 px-2 py-1 bg-yellow-500/20 border border-yellow-500/50 rounded text-xs text-yellow-400">
          Viewing move {(viewingMoveIndex ?? 0) + 1} of {moves.length}
        </div>
      )}

      <div className="space-y-1 max-h-[250px] overflow-y-auto">
        {movePairs.map(({ moveNumber, white, black }) => {
          const whiteIndex = (moveNumber - 1) * 2;
          const blackIndex = whiteIndex + 1;
          const isWhiteViewing = viewingMoveIndex === whiteIndex;
          const isBlackViewing = viewingMoveIndex === blackIndex;
          const isWhiteCurrent = currentMoveIndex === whiteIndex;
          const isBlackCurrent = currentMoveIndex === blackIndex;

          const getButtonClass = (isViewing: boolean, isCurrent: boolean) => {
            if (isViewing) return 'bg-blue-500/30 text-blue-300 ring-1 ring-blue-500';
            if (isCurrent) return 'bg-yellow-500/30 text-yellow-300';
            return onMoveClick ? 'hover:bg-gray-700 text-gray-300 cursor-pointer' : 'text-gray-300 cursor-default';
          };

          return (
            <div key={moveNumber} className="flex items-center gap-2 text-sm">
              <span className="w-8 text-gray-500 font-mono">{moveNumber}.</span>
              <button
                onClick={() => onMoveClick?.(whiteIndex)}
                disabled={!onMoveClick}
                className={`flex-1 text-left px-2 py-1 rounded font-mono transition ${getButtonClass(isWhiteViewing, isWhiteCurrent)}`}
              >
                {white && formatMove(white)}
              </button>
              {black && (
                <button
                  onClick={() => onMoveClick?.(blackIndex)}
                  disabled={!onMoveClick}
                  className={`flex-1 text-left px-2 py-1 rounded font-mono transition ${getButtonClass(isBlackViewing, isBlackCurrent)}`}
                >
                  {formatMove(black)}
                </button>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}

export default MoveHistory;
