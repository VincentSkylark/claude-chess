import { useState, useCallback } from 'react';
import { Menu, GameOptions } from './components/Menu';
import { Board } from './components/Board';
import { GameInfo, AIThinkingIndicator } from './components/GameInfo';
import { MoveHistory } from './components/MoveHistory';
import { useGameState, useAIGame } from './hooks';
import { Position, GameMode, PieceType, AIDifficulty } from './types/chess';
import './App.css';

function App() {
  // Local game state (for multiplayer/offline)
  const localGame = useGameState();

  // AI game state (with backend integration)
  const aiGame = useAIGame();

  const [showMenu, setShowMenu] = useState(true);
  const [gameOptions, setGameOptions] = useState<GameOptions>({});
  const [gameMode, setGameMode] = useState<GameMode | null>(null);

  // Determine which game state to use
  const isAIGame = gameMode === 'ai';
  const isOnlineGame = isAIGame && aiGame.gameState.isInitialized;

  // Get current game state
  const gameState = isOnlineGame ? aiGame.gameState : localGame.gameState;
  const validMoves = isOnlineGame ? aiGame.validMoves : localGame.validMoves;
  const lastMove = isOnlineGame ? aiGame.lastMove : localGame.lastMove;
  const kingInCheck = isOnlineGame ? aiGame.kingInCheck : localGame.kingInCheck;

  const handleMove = useCallback(async (from: Position, to: Position, promotion?: PieceType) => {
    if (isOnlineGame) {
      await aiGame.makeMove(from, to, promotion);
    } else {
      localGame.makeMove(from, to, promotion);
    }
  }, [isOnlineGame, aiGame, localGame]);

  const handleStartGame = useCallback(async (mode: GameMode, options?: GameOptions) => {
    setGameMode(mode);
    setGameOptions(options || {});

    if (mode === 'ai') {
      // Start AI game with backend
      await aiGame.startNewGame((options?.difficulty || 2) as AIDifficulty);
    } else {
      // Start local multiplayer game
      localGame.startNewGame(mode);
    }

    setShowMenu(false);
  }, [aiGame, localGame]);

  const handleBackToMenu = useCallback(() => {
    setShowMenu(true);
    setGameMode(null);
    setGameOptions({});
  }, []);

  const handleUndoMove = useCallback(async () => {
    if (isOnlineGame) {
      await aiGame.undoMove();
    } else {
      localGame.undoMove();
    }
  }, [isOnlineGame, aiGame, localGame]);

  if (showMenu) {
    return <Menu onStartGame={handleStartGame} />;
  }

  const canUndo = isAIGame && gameState.moveHistory.length > 0;
  const isDisabled = gameState.isCheckmate || gameState.isStalemate || (isOnlineGame && aiGame.gameState.isAIThinking);

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      {/* AI Thinking Indicator */}
      <AIThinkingIndicator isVisible={isOnlineGame && aiGame.gameState.isAIThinking} />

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
            {isAIGame ? (
              <span>
                vs AI (Level {gameOptions.difficulty || 2})
                {isOnlineGame && aiGame.gameState.isAIThinking && (
                  <span className="ml-2 text-blue-400 animate-pulse">Thinking...</span>
                )}
              </span>
            ) : (
              <span>
                {gameOptions.hostIP ? 'Hosting' : 'Multiplayer'}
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
              disabled={isDisabled}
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
