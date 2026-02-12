import { Piece } from '../../types/chess';
import { getPieceSymbol } from '../../utils/chess';

interface ChessPieceProps {
  piece: Piece;
  isDragging?: boolean;
}

export function ChessPiece({ piece, isDragging = false }: ChessPieceProps) {
  const symbol = getPieceSymbol(piece);

  return (
    <div
      className={`
        w-full h-full flex items-center justify-center
        text-5xl md:text-6xl cursor-grab select-none
        transition-transform duration-150
        ${isDragging ? 'scale-110 opacity-80 cursor-grabbing' : 'hover:scale-105'}
        ${piece.color === 'white' ? 'text-white drop-shadow-[0_2px_2px_rgba(0,0,0,0.8)]' : 'text-gray-900 drop-shadow-[0_1px_1px_rgba(255,255,255,0.3)]'}
      `}
      draggable
    >
      {symbol}
    </div>
  );
}

export default ChessPiece;
