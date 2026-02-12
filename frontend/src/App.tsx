import { useState } from 'react';
import { Board } from './components/Board';
import { GameInfo } from './components/GameInfo';
import { useGameState } from './hooks';
import { Position, GameMode, AIDifficulty, PieceType } from './types/chess';
import './App.css';

function App() {
  const {
    gameState,
    validMoves,
    lastMove,
    kingInCheck,
    makeMove,
    startNewGame,
  } = useGameState();

  const [showMenu, setShowMenu] = useState(true);
  const [selectedDifficulty, setSelectedDifficulty] = useState<AIDifficulty>(2);

  const handleMove = (from: Position, to: Position, promotion?: PieceType) => {
    makeMove(from, to, promotion);
  };

  const handleStartGame = (mode: GameMode) => {
    startNewGame(mode, selectedDifficulty);
    setShowMenu(false);
  };

  const handleBackToMenu = () => {
    setShowMenu(true);
  };

  if (showMenu) {
    return (
      <div className="min-h-screen bg-gray-900 text-white">
        <header className="p-4 bg-gray-800 shadow-lg">
          <h1 className="text-3xl font-bold text-center">Chess Game</h1>
        </header>
        <main className="container mx-auto p-4">
          <div className="text-center text-gray-400 mt-8">
            <p className="text-xl mb-4">Select a game mode to start playing</p>

            {/* AI Difficulty Selector */}
            <div className="mb-6">
              <label className="block text-sm mb-2">AI Difficulty</label>
              <div className="flex justify-center gap-2">
                {[1, 2, 3].map(level => (
                  <button
                    key={level}
                    onClick={() => setSelectedDifficulty(level as AIDifficulty)}
                    className={`
                      px-4 py-2 rounded font-semibold transition
                      ${selectedDifficulty === level
                        ? 'bg-blue-600 text-white'
                        : 'bg-gray-700 text-gray-300 hover:bg-gray-600'
                      }
                    `}
                  >
                    Level {level}
                  </button>
                ))}
              </div>
              <p className="text-sm text-gray-500 mt-2">
                {selectedDifficulty === 1 && 'Beginner - Depth 2'}
                {selectedDifficulty === 2 && 'Intermediate - Depth 4'}
                {selectedDifficulty === 3 && 'Advanced - Depth 6'}
              </p>
            </div>

            {/* Game Mode Buttons */}
            <div className="mt-6 space-x-4">
              <button
                onClick={() => handleStartGame('ai')}
                className="px-6 py-3 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold transition"
              >
                Play vs AI
              </button>
              <button
                onClick={() => handleStartGame('multiplayer')}
                className="px-6 py-3 bg-green-600 hover:bg-green-700 rounded-lg font-semibold transition"
              >
                Play vs Friend
              </button>
            </div>

            {/* Board Preview */}
            <div className="mt-8 flex justify-center opacity-50">
              <div className="pointer-events-none">
                <Board
                  board={gameState.board}
                  currentTurn={gameState.currentTurn}
                  validMoves={[]}
                  lastMove={null}
                  kingInCheck={null}
                  onMove={() => {}}
                  disabled={true}
                />
              </div>
            </div>
          </div>
        </main>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <header className="p-4 bg-gray-800 shadow-lg">
        <div className="container mx-auto flex items-center justify-between">
          <button
            onClick={handleBackToMenu}
            className="text-gray-400 hover:text-white transition"
          >
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 19l-7-7m0 0l7-7m-7 7h18" />
            </svg>
          </button>
          <h1 className="text-2xl font-bold">Chess Game</h1>
          <div className="text-sm text-gray-400 capitalize">
            {gameState.gameMode === 'ai' ? `vs AI (Level ${gameState.aiDifficulty})` : 'Multiplayer'}
          </div>
        </div>
      </header>

      <main className="container mx-auto p-4">
        <div className="flex flex-col lg:flex-row items-center lg:items-start justify-center gap-6 mt-4">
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

          {/* Game Info Panel */}
          <GameInfo
            currentTurn={gameState.currentTurn}
            isCheck={gameState.isCheck}
            isCheckmate={gameState.isCheckmate}
            isStalemate={gameState.isStalemate}
            capturedPieces={gameState.capturedPieces}
            winner={gameState.winner}
          />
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
