import { Move } from '../../types/chess';
import { getPieceNotation } from '../../utils/chess';

interface MoveHistoryProps {
  moves: Move[];
  currentMoveIndex: number;
  onMoveClick?: (index: number) => void;
}

export function MoveHistory({ moves, currentMoveIndex, onMoveClick }: MoveHistoryProps) {
  // Group moves into pairs (white, black)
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

    if (move.captured) {
      // Add 'x' for captures if not already in notation
      if (!notation.includes('x')) {
        const piecePart = pieceSymbol;
        const posPart = move.notation;
        notation = piecePart + 'x' + posPart;
      }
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

  if (moves.length === 0) {
    return (
      <div className="bg-gray-800 rounded-lg p-4 shadow-lg">
        <h3 className="text-lg font-semibold mb-3 text-gray-400">Move History</h3>
        <p className="text-gray-500 text-sm">No moves yet</p>
      </div>
    );
  }

  return (
    <div className="bg-gray-800 rounded-lg p-4 shadow-lg max-h-[300px] overflow-y-auto">
      <h3 className="text-lg font-semibold mb-3 text-gray-400">Move History</h3>
      <div className="space-y-1">
        {movePairs.map(({ moveNumber, white, black }) => {
          const whiteIndex = (moveNumber - 1) * 2;
          const blackIndex = whiteIndex + 1;

          return (
            <div
              key={moveNumber}
              className="flex items-center gap-2 text-sm"
            >
              <span className="w-8 text-gray-500 font-mono">{moveNumber}.</span>
              <button
                onClick={() => onMoveClick?.(whiteIndex)}
                className={`
                  flex-1 text-left px-2 py-1 rounded font-mono transition
                  ${currentMoveIndex === whiteIndex
                    ? 'bg-yellow-500/30 text-yellow-300'
                    : 'hover:bg-gray-700 text-gray-300'
                  }
                `}
              >
                {white && formatMove(white)}
              </button>
              {black && (
                <button
                  onClick={() => onMoveClick?.(blackIndex)}
                  className={`
                    flex-1 text-left px-2 py-1 rounded font-mono transition
                    ${currentMoveIndex === blackIndex
                      ? 'bg-yellow-500/30 text-yellow-300'
                      : 'hover:bg-gray-700 text-gray-300'
                    }
                  `}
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
