import { useState, useCallback, useEffect } from 'react';
import { Board as BoardType, Position } from '../../types/chess';
import { Square } from './Square';
import { positionToAlgebraic } from '../../utils/chess';

interface BoardProps {
  board: BoardType;
  currentTurn: 'white' | 'black';
  validMoves: Position[];
  lastMove: { from: Position; to: Position } | null;
  kingInCheck: Position | null;
  onMove: (from: Position, to: Position, promotion?: 'queen' | 'rook' | 'bishop' | 'knight') => void;
  onSelect?: (position: Position | null) => void;
  disabled?: boolean;
  flipped?: boolean;
}

export function Board({
  board,
  currentTurn,
  validMoves,
  lastMove,
  kingInCheck,
  onMove,
  onSelect,
  disabled = false,
  flipped = false,
}: BoardProps) {
  const [selectedPosition, setSelectedPosition] = useState<Position | null>(null);
  const [draggedFrom, setDraggedFrom] = useState<Position | null>(null);

  // Clear selection when board/turn changes (e.g., after AI move)
  useEffect(() => {
    setSelectedPosition(null);
    setDraggedFrom(null);
  }, [board, currentTurn]);

  const isPositionEqual = (pos1: Position, pos2: Position): boolean => {
    return pos1.row === pos2.row && pos1.col === pos2.col;
  };

  const isValidMoveTarget = (pos: Position): boolean => {
    return validMoves.some(move => isPositionEqual(move, pos));
  };

  const isLastMoveSquare = (pos: Position): boolean => {
    if (!lastMove) return false;
    return isPositionEqual(lastMove.from, pos) || isPositionEqual(lastMove.to, pos);
  };

  const isCheckSquare = (pos: Position): boolean => {
    if (!kingInCheck) return false;
    return isPositionEqual(kingInCheck, pos);
  };

  const handleSquareClick = useCallback((position: Position) => {
    if (disabled) return;

    const piece = board[position.row][position.col];

    if (selectedPosition) {
      // A piece is already selected
      if (isValidMoveTarget(position)) {
        // Valid move target - make the move
        onMove(selectedPosition, position);
        setSelectedPosition(null);
        onSelect?.(null);
      } else if (piece && piece.color === currentTurn) {
        // Select a different piece of the same color
        setSelectedPosition(position);
        onSelect?.(position);
      } else {
        // Invalid click - deselect
        setSelectedPosition(null);
        onSelect?.(null);
      }
    } else {
      // No piece selected
      if (piece && piece.color === currentTurn) {
        // Select this piece
        setSelectedPosition(position);
        onSelect?.(position);
      }
    }
  }, [board, currentTurn, selectedPosition, validMoves, onMove, onSelect, disabled]);

  const handleDragStart = useCallback((position: Position, e: React.DragEvent) => {
    if (disabled) return;

    const piece = board[position.row][position.col];
    if (piece && piece.color === currentTurn) {
      setDraggedFrom(position);
      setSelectedPosition(position);
      // Set drag image
      e.dataTransfer.effectAllowed = 'move';
      e.dataTransfer.setData('text/plain', positionToAlgebraic(position));
    }
  }, [board, currentTurn, disabled]);

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.dataTransfer.dropEffect = 'move';
  }, []);

  const handleDrop = useCallback((toPosition: Position, e: React.DragEvent) => {
    e.preventDefault();
    if (disabled) return;

    if (draggedFrom && isValidMoveTarget(toPosition)) {
      onMove(draggedFrom, toPosition);
    }
    setDraggedFrom(null);
    setSelectedPosition(null);
  }, [draggedFrom, validMoves, onMove, disabled]);

  // Generate board squares
  const renderBoard = () => {
    const rows = flipped ? [7, 6, 5, 4, 3, 2, 1, 0] : [0, 1, 2, 3, 4, 5, 6, 7];
    const cols = flipped ? [7, 6, 5, 4, 3, 2, 1, 0] : [0, 1, 2, 3, 4, 5, 6, 7];

    return rows.map(row => (
      <div key={row} className="flex">
        {cols.map(col => {
          const position = { row, col };
          const piece = board[row][col];
          const isSelected = selectedPosition ? isPositionEqual(selectedPosition, position) : false;
          const isValidMove = selectedPosition ? isValidMoveTarget(position) : false;

          return (
            <Square
              key={`${row}-${col}`}
              position={position}
              piece={piece}
              isSelected={isSelected}
              isValidMove={isValidMove}
              isLastMove={isLastMoveSquare(position)}
              isCheck={isCheckSquare(position)}
              onClick={handleSquareClick}
              onDragStart={handleDragStart}
              onDragOver={handleDragOver}
              onDrop={handleDrop}
            />
          );
        })}
      </div>
    ));
  };

  return (
    <div className="relative inline-block">
      {/* Board frame */}
      <div className="bg-amber-900 p-2 rounded-lg shadow-2xl">
        {/* Board grid */}
        <div className="grid">
          {renderBoard()}
        </div>
      </div>
    </div>
  );
}

export default Board;
