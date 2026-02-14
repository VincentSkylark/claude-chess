import { useState, useCallback } from 'react';
import { Menu, GameOptions } from './components/Menu';
import { Board } from './components/Board';
import { GameInfo, AIThinkingIndicator, ConnectionStatus } from './components/GameInfo';
import { MoveHistory } from './components/MoveHistory';
import { useGameState, useAIGame, useMultiplayerGame } from './hooks';
import { Position, GameMode, PieceType, AIDifficulty, Board as BoardType } from './types/chess';
import './App.css';

function App() {
  // Local game state (for offline play)
  const localGame = useGameState();

  // AI game state (with backend integration)
  const aiGame = useAIGame();

  // Multiplayer game state (with WebSocket)
  const multiplayerGame = useMultiplayerGame();

  const [showMenu, setShowMenu] = useState(true);
  const [gameOptions, setGameOptions] = useState<GameOptions>({});
  const [gameMode, setGameMode] = useState<GameMode | null>(null);

  // Determine which game state to use
  const isAIGame = gameMode === 'ai';
  const isMultiplayerGame = gameMode === 'multiplayer';
  const isOnlineGame = isAIGame && aiGame.gameState.isInitialized;
  const isWSConnected = isMultiplayerGame && multiplayerGame.gameState.isConnected;
  const isLocalGame = !isOnlineGame && !isWSConnected;

  // Check if viewing history in local game
  const isViewingHistory = isLocalGame && localGame.viewingMoveIndex !== null;

  // Get current game state based on mode
  const getGameState = () => {
    if (isOnlineGame) return aiGame.gameState;
    if (isWSConnected) return multiplayerGame.gameState;
    return localGame.gameState;
  };

  const getValidMoves = () => {
    if (isOnlineGame) return aiGame.validMoves;
    if (isWSConnected) return multiplayerGame.validMoves;
    // No valid moves when viewing history
    if (isViewingHistory) return [];
    return localGame.validMoves;
  };

  const getLastMove = () => {
    if (isOnlineGame) return aiGame.lastMove;
    if (isWSConnected) return multiplayerGame.lastMove;
    return localGame.lastMove;
  };

  const getKingInCheck = () => {
    if (isOnlineGame) return aiGame.kingInCheck;
    if (isWSConnected) return multiplayerGame.kingInCheck;
    return localGame.kingInCheck;
  };

  // Get board - use viewing board when viewing history
  const getBoard = (): BoardType => {
    if (isViewingHistory && localGame.viewingBoard) {
      return localGame.viewingBoard;
    }
    return getGameState().board;
  };

  // Check if board should be flipped (when player is black)
  const shouldFlipBoard = isOnlineGame && aiGame.gameState.playerColor === 'black';

  const gameState = getGameState();
  const board = getBoard();
  const validMoves = getValidMoves();
  const lastMove = getLastMove();
  const kingInCheck = getKingInCheck();

  const handleMove = useCallback(async (from: Position, to: Position, promotion?: PieceType) => {
    // Can't move while viewing history
    if (isViewingHistory) return;

    if (isOnlineGame) {
      await aiGame.makeMove(from, to, promotion);
    } else if (isWSConnected) {
      multiplayerGame.makeMove(from, to, promotion);
    } else {
      localGame.makeMove(from, to, promotion);
    }
  }, [isOnlineGame, isWSConnected, isViewingHistory, aiGame, multiplayerGame, localGame]);

  const handleStartGame = useCallback(async (mode: GameMode, options?: GameOptions) => {
    setGameMode(mode);
    setGameOptions(options || {});

    if (mode === 'ai') {
      // Try to start AI game with backend, fall back to local if unavailable
      try {
        await aiGame.startNewGame(
          (options?.difficulty || 2) as AIDifficulty,
          options?.playerColor || 'white'
        );
      } catch (error) {
        console.warn('Backend unavailable, using local AI mode:', error);
        // Fall back to local game mode for AI
        localGame.startNewGame(mode, (options?.difficulty || 2) as AIDifficulty);
      }
    } else if (mode === 'multiplayer') {
      // Start multiplayer game via WebSocket
      const gameId = options?.hostIP || generateGameId();
      multiplayerGame.startGame(gameId, !!options?.hostIP);
    } else {
      // Start local game
      localGame.startNewGame(mode);
    }

    setShowMenu(false);
  }, [aiGame, multiplayerGame, localGame]);

  const handleBackToMenu = useCallback(() => {
    // Disconnect multiplayer if connected
    if (isWSConnected) {
      multiplayerGame.disconnect();
    }

    setShowMenu(true);
    setGameMode(null);
    setGameOptions({});
  }, [isWSConnected, multiplayerGame]);

  const handleUndoMove = useCallback(async () => {
    if (isOnlineGame) {
      await aiGame.undoMove();
    } else if (!isWSConnected) {
      localGame.undoMove();
    }
    // No undo in multiplayer
  }, [isOnlineGame, isWSConnected, aiGame, localGame]);

  const handleViewMove = useCallback((moveIndex: number) => {
    if (isLocalGame) {
      localGame.viewBoardAtMove(moveIndex);
    }
  }, [isLocalGame, localGame]);

  const handleReturnToCurrent = useCallback(() => {
    if (isLocalGame) {
      localGame.returnToCurrentPosition();
    }
  }, [isLocalGame, localGame]);

  const handleSelectSquare = useCallback((position: Position | null) => {
    if (isOnlineGame) {
      aiGame.selectSquareDirect(position);
    } else if (isLocalGame) {
      localGame.selectSquareDirect(position);
    }
    // Multiplayer games handle selection internally
  }, [isOnlineGame, isLocalGame, aiGame, localGame]);

  if (showMenu) {
    return <Menu onStartGame={handleStartGame} />;
  }

  const canUndo = isAIGame && gameState.moveHistory.length > 0 && !isWSConnected;
  const isDisabled = gameState.isCheckmate || gameState.isStalemate ||
    (isOnlineGame && aiGame.gameState.isAIThinking) ||
    (isWSConnected && !multiplayerGame.isMyTurn) ||
    isViewingHistory;

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      {/* AI Thinking Indicator */}
      <AIThinkingIndicator isVisible={isOnlineGame && aiGame.gameState.isAIThinking} />

      {/* Viewing History Indicator */}
      {isViewingHistory && (
        <div className="fixed top-20 left-1/2 transform -translate-x-1/2 z-40">
          <div className="bg-blue-900/90 border border-blue-500 rounded-lg px-4 py-2 shadow-lg">
            <div className="flex items-center gap-2">
              <svg className="w-5 h-5 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span className="text-blue-300">Viewing move {(localGame.viewingMoveIndex ?? 0) + 1}</span>
              <button
                onClick={handleReturnToCurrent}
                className="ml-2 text-xs px-2 py-1 bg-blue-600 hover:bg-blue-700 rounded transition"
              >
                Return to current
              </button>
            </div>
          </div>
        </div>
      )}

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
                vs AI (Level {gameOptions.difficulty || 2}) - Playing as {gameOptions.playerColor || 'white'}
                {isOnlineGame && aiGame.gameState.isAIThinking && (
                  <span className="ml-2 text-blue-400 animate-pulse">Thinking...</span>
                )}
              </span>
            ) : isMultiplayerGame ? (
              <span>
                {multiplayerGame.gameState.playerColor ? (
                  <span>Playing as {multiplayerGame.gameState.playerColor}</span>
                ) : (
                  <span>Multiplayer</span>
                )}
                {isWSConnected && !multiplayerGame.isMyTurn && (
                  <span className="ml-2 text-yellow-400">Opponent's turn</span>
                )}
                {isWSConnected && multiplayerGame.isMyTurn && (
                  <span className="ml-2 text-green-400">Your turn</span>
                )}
              </span>
            ) : (
              <span>Local Game</span>
            )}
          </div>
        </div>
      </header>

      <main className="container mx-auto p-4">
        <div className="flex flex-col lg:flex-row items-start justify-center gap-6 mt-4">
          {/* Chess Board */}
          <div className="flex justify-center">
            <Board
              board={board}
              currentTurn={gameState.currentTurn}
              validMoves={validMoves}
              lastMove={lastMove}
              kingInCheck={kingInCheck}
              onMove={handleMove}
              onSelect={handleSelectSquare}
              disabled={isDisabled}
              flipped={shouldFlipBoard}
            />
          </div>

          {/* Side Panel */}
          <div className="flex flex-col gap-4 min-w-[280px]">
            {/* Connection Status (for multiplayer) */}
            {isMultiplayerGame && (
              <ConnectionStatus
                isConnected={multiplayerGame.gameState.isConnected}
                isConnecting={multiplayerGame.gameState.isConnecting}
                isWaitingForOpponent={multiplayerGame.gameState.isWaitingForOpponent}
                opponentDisconnected={multiplayerGame.gameState.opponentDisconnected}
                connectionError={multiplayerGame.gameState.connectionError}
              />
            )}

            {/* Game Info Panel */}
            <GameInfo
              currentTurn={gameState.currentTurn}
              isCheck={gameState.isCheck}
              isCheckmate={gameState.isCheckmate}
              isStalemate={gameState.isStalemate}
              capturedPieces={gameState.capturedPieces}
              onUndo={handleUndoMove}
              canUndo={canUndo && !isViewingHistory}
            />

            {/* Move History */}
            <MoveHistory
              moves={gameState.moveHistory}
              currentMoveIndex={gameState.moveHistory.length - 1}
              viewingMoveIndex={isLocalGame ? localGame.viewingMoveIndex ?? undefined : undefined}
              onMoveClick={isLocalGame ? handleViewMove : undefined}
              onReturnToCurrent={isLocalGame ? handleReturnToCurrent : undefined}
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

// Utility function to generate a game ID
function generateGameId(): string {
  const chars = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';
  let result = 'game_';
  for (let i = 0; i < 8; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  return result;
}

export default App;
