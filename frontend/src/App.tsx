import { useState, useCallback } from 'react';
import { Menu, GameOptions } from './components/Menu';
import { Board } from './components/Board';
import { GameInfo } from './components/GameInfo';
import { MoveHistory } from './components/MoveHistory';
import { useGameState } from './hooks';
import { Position, GameMode, PieceType } from './types/chess';
import './App.css';

function App() {
  const {
    gameState,
    validMoves,
    lastMove,
    kingInCheck,
    makeMove,
    startNewGame,
    undoMove,
  } = useGameState();

  const [showMenu, setShowMenu] = useState(true);
  const [gameOptions, setGameOptions] = useState<GameOptions>({});

  const handleMove = useCallback((from: Position, to: Position, promotion?: PieceType) => {
    makeMove(from, to, promotion);
  }, [makeMove]);

  const handleStartGame = useCallback((mode: GameMode, options?: GameOptions) => {
    startNewGame(mode, options?.difficulty);
    setGameOptions(options || {});
    setShowMenu(false);
  }, [startNewGame]);

  const handleBackToMenu = useCallback(() => {
    setShowMenu(true);
    setGameOptions({});
  }, []);

  const handleUndoMove = useCallback(() => {
    undoMove();
  }, [undoMove]);

  if (showMenu) {
    return <Menu onStartGame={handleStartGame} />;
  }

  const isAIGame = gameState.gameMode === 'ai';
  const canUndo = isAIGame && gameState.moveHistory.length > 0;

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <header className="p-4 bg-gray-800 shadow-lg">
        <div className="container mx-auto flex items-center justify-between">
          <button
            onClick={handleBackToMenu}
            className="text-gray-400 hover:text-white transition flex items-center gap-2"
          >
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 19l-7-7m0 0l7-7m-7 7h18" />
            </svg>
            Menu
          </button>
          <h1 className="text-2xl font-bold">Chess Game</h1>
          <div className="text-sm text-gray-400 capitalize">
            {isAIGame ? `vs AI (Level ${gameState.aiDifficulty})` : (
              <span>
                {gameOptions.hostIP ? 'Hosting' : 'Connected'}
                {gameOptions.hostIP && <span className="ml-1">({gameOptions.hostIP})</span>}
                {gameOptions.connectIP && <span className="ml-1">({gameOptions.connectIP})</span>}
              </span>
            )}
          </div>
        </div>
      </header>

      <main className="container mx-auto p-4">
        <div className="flex flex-col lg:flex-row items-start justify-center gap-6 mt-4">
          {/* Chess Board */}
          <div className="flex justify-center">
            <Board
              board={gameState.board}
              currentTurn={gameState.currentTurn}
              validMoves={validMoves}
              lastMove={lastMove}
              kingInCheck={kingInCheck}
              onMove={handleMove}
              disabled={gameState.isCheckmate || gameState.isStalemate}
            />
          </div>

          {/* Side Panel */}
          <div className="flex flex-col gap-4 min-w-[280px]">
            {/* Game Info Panel */}
            <GameInfo
              currentTurn={gameState.currentTurn}
              isCheck={gameState.isCheck}
              isCheckmate={gameState.isCheckmate}
              isStalemate={gameState.isStalemate}
              capturedPieces={gameState.capturedPieces}
              winner={gameState.winner}
              onUndo={handleUndoMove}
              canUndo={canUndo}
            />

            {/* Move History */}
            <MoveHistory
              moves={gameState.moveHistory}
              currentMoveIndex={gameState.moveHistory.length - 1}
            />
          </div>
        </div>

        {/* Game Over Actions */}
        {(gameState.isCheckmate || gameState.isStalemate) && (
          <div className="text-center mt-6">
            <button
              onClick={handleBackToMenu}
              className="px-6 py-3 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold transition"
            >
              Back to Menu
            </button>
          </div>
        )}
      </main>
    </div>
  );
}

export default App;
