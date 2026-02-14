import { useState, useEffect } from 'react';
import { Board } from '../Board';
import { GameMode, AIDifficulty, Board as BoardType, PieceColor } from '../../types/chess';
import { createInitialBoard } from '../../utils/chess';

interface MenuProps {
  onStartGame: (mode: GameMode, options?: GameOptions) => void;
}

export interface GameOptions {
  difficulty?: AIDifficulty;
  hostIP?: string;
  connectIP?: string;
  playerColor?: PieceColor;
}

type MenuView = 'main' | 'ai' | 'multiplayer';

export function Menu({ onStartGame }: MenuProps) {
  const [view, setView] = useState<MenuView>('main');
  const [selectedDifficulty, setSelectedDifficulty] = useState<AIDifficulty>(2);
  const [selectedColor, setSelectedColor] = useState<PieceColor>('white');
  const [connectIP, setConnectIP] = useState('');
  const [hostIP, setHostIP] = useState<string>('');
  const [ipError, setIpError] = useState('');
  const [previewBoard] = useState<BoardType>(createInitialBoard);

  // Get local IP address for hosting
  useEffect(() => {
    // We'll use a public API to get the user's public IP
    // In a real app, this would be done via the backend
    const fetchIP = async () => {
      try {
        // Try to get public IP - this is a common public service
        const response = await fetch('https://api.ipify.org?format=json');
        const data = await response.json();
        setHostIP(data.ip);
      } catch {
        // Fallback to localhost for development
        setHostIP('localhost');
      }
    };
    fetchIP();
  }, []);

  const validateIP = (ip: string): boolean => {
    // Basic IP validation (supports IPv4 and localhost)
    const ipv4Regex = /^(\d{1,3}\.){3}\d{1,3}(:\d+)?$/;
    const localhostRegex = /^localhost(:\d+)?$/;
    return ipv4Regex.test(ip) || localhostRegex.test(ip);
  };

  const handlePlayVsAI = () => {
    setView('ai');
  };

  const handlePlayVsFriend = () => {
    setView('multiplayer');
  };

  const handleBackToMain = () => {
    setView('main');
    setIpError('');
  };

  const handleStartAIGame = () => {
    onStartGame('ai', { difficulty: selectedDifficulty, playerColor: selectedColor });
  };

  const handleConnectToGame = () => {
    const ipToConnect = connectIP.trim();
    if (!ipToConnect) {
      setIpError('Please enter an IP address');
      return;
    }
    if (!validateIP(ipToConnect)) {
      setIpError('Please enter a valid IP address (e.g., 192.168.1.1:8080)');
      return;
    }
    onStartGame('multiplayer', { connectIP: ipToConnect });
  };

  const handleHostGame = () => {
    onStartGame('multiplayer', { hostIP });
  };

  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
    } catch (err) {
      console.error('Failed to copy:', err);
    }
  };

  const renderMainMenu = () => (
    <div className="text-center">
      <p className="text-xl mb-8 text-gray-300">Select a game mode to start playing</p>

      <div className="flex flex-col gap-4 max-w-md mx-auto">
        <button
          onClick={handlePlayVsAI}
          className="w-full px-6 py-4 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold transition flex items-center justify-center gap-3"
        >
          <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9.75 17L9 20l-1 1h8l-1-1-.75-3M3 13h18M5 17h14a2 2 0 002-2V5a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
          </svg>
          Play vs AI
        </button>

        <button
          onClick={handlePlayVsFriend}
          className="w-full px-6 py-4 bg-green-600 hover:bg-green-700 rounded-lg font-semibold transition flex items-center justify-center gap-3"
        >
          <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
          </svg>
          Play vs Friend
        </button>
      </div>

      {/* Board Preview */}
      <div className="mt-10 flex justify-center opacity-60">
        <div className="pointer-events-none transform scale-75">
          <Board
            board={previewBoard}
            currentTurn="white"
            validMoves={[]}
            lastMove={null}
            kingInCheck={null}
            onMove={() => {}}
            disabled={true}
          />
        </div>
      </div>
    </div>
  );

  const renderAIMenu = () => (
    <div className="text-center max-w-md mx-auto">
      <button
        onClick={handleBackToMain}
        className="flex items-center gap-2 text-gray-400 hover:text-white transition mb-6"
      >
        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 19l-7-7m0 0l7-7m-7 7h18" />
        </svg>
        Back
      </button>

      <h2 className="text-2xl font-bold mb-2">Play vs AI</h2>
      <p className="text-gray-400 mb-6">Choose your settings</p>

      {/* Side Selection */}
      <div className="mb-6">
        <h3 className="text-sm font-semibold text-gray-300 mb-3 uppercase tracking-wider">Play as</h3>
        <div className="flex gap-3">
          <button
            onClick={() => setSelectedColor('white')}
            className={`flex-1 p-4 rounded-lg border-2 transition flex flex-col items-center gap-2
              ${selectedColor === 'white'
                ? 'border-white bg-white/20'
                : 'border-gray-700 hover:border-gray-600'
              }`}
          >
            <span className="text-3xl">♔</span>
            <span className="font-semibold">White</span>
            <span className="text-xs text-gray-400">Move first</span>
          </button>
          <button
            onClick={() => setSelectedColor('black')}
            className={`flex-1 p-4 rounded-lg border-2 transition flex flex-col items-center gap-2
              ${selectedColor === 'black'
                ? 'border-gray-400 bg-gray-600/40'
                : 'border-gray-700 hover:border-gray-600'
              }`}
          >
            <span className="text-3xl">♚</span>
            <span className="font-semibold">Black</span>
            <span className="text-xs text-gray-400">AI moves first</span>
          </button>
        </div>
      </div>

      {/* Difficulty Selector */}
      <div className="mb-6">
        <h3 className="text-sm font-semibold text-gray-300 mb-3 uppercase tracking-wider">Difficulty</h3>
        <div className="flex flex-col gap-3">
          {[
            { level: 1 as AIDifficulty, name: 'Beginner', desc: 'Depth 2 - Perfect for learning', color: 'green' },
            { level: 2 as AIDifficulty, name: 'Intermediate', desc: 'Depth 4 - A fair challenge', color: 'yellow' },
            { level: 3 as AIDifficulty, name: 'Advanced', desc: 'Depth 6 - Expert level', color: 'red' },
          ].map(({ level, name, desc, color }) => (
            <button
              key={level}
              onClick={() => setSelectedDifficulty(level)}
              className={`
                p-4 rounded-lg border-2 transition text-left
                ${selectedDifficulty === level
                  ? `border-${color}-500 bg-${color}-500/20`
                  : 'border-gray-700 hover:border-gray-600'
                }
              `}
            >
              <div className="flex items-center justify-between">
                <div>
                  <div className="font-semibold text-white">{name}</div>
                  <div className="text-sm text-gray-400">{desc}</div>
                </div>
                <div className={`w-5 h-5 rounded-full border-2 ${
                  selectedDifficulty === level
                    ? `border-${color}-500 bg-${color}-500`
                    : 'border-gray-600'
                }`}>
                  {selectedDifficulty === level && (
                    <svg className="w-full h-full text-white p-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
                    </svg>
                  )}
                </div>
              </div>
            </button>
          ))}
        </div>
      </div>

      <button
        onClick={handleStartAIGame}
        className="w-full px-6 py-3 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold transition"
      >
        Start Game
      </button>
    </div>
  );

  const renderMultiplayerMenu = () => (
    <div className="text-center max-w-md mx-auto">
      <button
        onClick={handleBackToMain}
        className="flex items-center gap-2 text-gray-400 hover:text-white transition mb-6"
      >
        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 19l-7-7m0 0l7-7m-7 7h18" />
        </svg>
        Back
      </button>

      <h2 className="text-2xl font-bold mb-2">Play vs Friend</h2>
      <p className="text-gray-400 mb-6">Host a game or connect to a friend</p>

      {/* Host Game Section */}
      <div className="bg-gray-800 rounded-lg p-4 mb-4">
        <h3 className="font-semibold mb-3 flex items-center gap-2">
          <svg className="w-5 h-5 text-green-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />
          </svg>
          Host Game
        </h3>
        <p className="text-sm text-gray-400 mb-3">Share this address with your friend:</p>
        <div className="flex items-center gap-2">
          <div className="flex-1 bg-gray-900 rounded px-3 py-2 font-mono text-green-400">
            {hostIP || 'Loading...'}
          </div>
          <button
            onClick={() => copyToClipboard(hostIP)}
            className="p-2 bg-gray-700 hover:bg-gray-600 rounded transition"
            title="Copy to clipboard"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
            </svg>
          </button>
        </div>
        <button
          onClick={handleHostGame}
          className="w-full mt-3 px-4 py-2 bg-green-600 hover:bg-green-700 rounded-lg font-semibold transition"
        >
          Start Hosting
        </button>
      </div>

      {/* Connect to Game Section */}
      <div className="bg-gray-800 rounded-lg p-4">
        <h3 className="font-semibold mb-3 flex items-center gap-2">
          <svg className="w-5 h-5 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 01-9 9m9-9a9 9 0 00-9-9m9 9H3m9 9a9 9 0 01-9-9m9 9c1.657 0 3-4.03 3-9s-1.343-9-3-9m0 18c-1.657 0-3-4.03-3-9s1.343-9 3-9m-9 9a9 9 0 019-9" />
          </svg>
          Connect to Game
        </h3>
        <p className="text-sm text-gray-400 mb-3">Enter your friend's IP address:</p>
        <input
          type="text"
          value={connectIP}
          onChange={(e) => {
            setConnectIP(e.target.value);
            setIpError('');
          }}
          placeholder="e.g., 192.168.1.100:8080"
          className="w-full bg-gray-900 rounded px-3 py-2 font-mono text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
        {ipError && (
          <p className="text-red-400 text-sm mt-2">{ipError}</p>
        )}
        <button
          onClick={handleConnectToGame}
          className="w-full mt-3 px-4 py-2 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold transition"
        >
          Connect
        </button>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <header className="p-4 bg-gray-800 shadow-lg">
        <h1 className="text-3xl font-bold text-center">Chess Game</h1>
      </header>
      <main className="container mx-auto p-4 mt-8">
        {view === 'main' && renderMainMenu()}
        {view === 'ai' && renderAIMenu()}
        {view === 'multiplayer' && renderMultiplayerMenu()}
      </main>
    </div>
  );
}

export default Menu;
