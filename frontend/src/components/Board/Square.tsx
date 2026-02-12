import { Piece, Position } from '../../types/chess';
import { ChessPiece } from '../Pieces';
import { isLightSquare } from '../../utils/chess';

interface SquareProps {
  position: Position;
  piece: Piece | null;
  isSelected: boolean;
  isValidMove: boolean;
  isLastMove: boolean;
  isCheck?: boolean;
  onClick: (position: Position) => void;
  onDragStart: (position: Position, e: React.DragEvent) => void;
  onDragOver: (e: React.DragEvent) => void;
  onDrop: (position: Position, e: React.DragEvent) => void;
}

export function Square({
  position,
  piece,
  isSelected,
  isValidMove,
  isLastMove,
  isCheck,
  onClick,
  onDragStart,
  onDragOver,
  onDrop,
}: SquareProps) {
  const { row, col } = position;
  const isLight = isLightSquare(row, col);

  // Determine background color
  let bgColor = isLight ? 'bg-amber-100' : 'bg-amber-700';

  if (isSelected) {
    bgColor = 'bg-yellow-400';
  } else if (isCheck) {
    bgColor = 'bg-red-500';
  } else if (isLastMove) {
    bgColor = isLight ? 'bg-yellow-200' : 'bg-yellow-600';
  }

  const handleDragStart = (e: React.DragEvent) => {
    if (piece) {
      onDragStart(position, e);
    }
  };

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    onDragOver(e);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    onDrop(position, e);
  };

  return (
    <div
      className={`
        relative w-full aspect-square
        ${bgColor}
        transition-colors duration-150
        flex items-center justify-center
        cursor-pointer
      `}
      onClick={() => onClick(position)}
      onDragStart={handleDragStart}
      onDragOver={handleDragOver}
      onDrop={handleDrop}
    >
      {/* Valid move indicator */}
      {isValidMove && !piece && (
        <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
          <div className="w-4 h-4 rounded-full bg-green-500 opacity-50" />
        </div>
      )}

      {/* Capture indicator */}
      {isValidMove && piece && (
        <div className="absolute inset-0 border-4 border-green-500 opacity-50 rounded pointer-events-none" />
      )}

      {/* Piece */}
      {piece && <ChessPiece piece={piece} />}

      {/* Coordinates (optional, shown on edges) */}
      {col === 0 && (
        <span className="absolute left-0.5 top-0.5 text-xs font-bold opacity-60">
          {8 - row}
        </span>
      )}
      {row === 7 && (
        <span className="absolute right-0.5 bottom-0.5 text-xs font-bold opacity-60">
          {String.fromCharCode(97 + col)}
        </span>
      )}
    </div>
  );
}

export default Square;
