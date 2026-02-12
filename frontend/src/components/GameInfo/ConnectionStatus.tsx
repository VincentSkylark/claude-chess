interface ConnectionStatusProps {
  isConnected: boolean;
  isConnecting: boolean;
  isWaitingForOpponent: boolean;
  opponentDisconnected: boolean;
  connectionError: string | null;
}

export function ConnectionStatus({
  isConnected,
  isConnecting,
  isWaitingForOpponent,
  opponentDisconnected,
  connectionError,
}: ConnectionStatusProps) {
  if (opponentDisconnected) {
    return (
      <div className="bg-red-900/50 border border-red-500 rounded-lg p-3 mb-4">
        <div className="flex items-center gap-2 text-red-400">
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <span className="font-medium">Opponent Disconnected</span>
        </div>
        <p className="text-sm text-red-300 mt-1">{connectionError || 'Your opponent has left the game'}</p>
      </div>
    );
  }

  if (connectionError) {
    return (
      <div className="bg-red-900/50 border border-red-500 rounded-lg p-3 mb-4">
        <div className="flex items-center gap-2 text-red-400">
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span className="font-medium">Connection Error</span>
        </div>
        <p className="text-sm text-red-300 mt-1">{connectionError}</p>
      </div>
    );
  }

  if (isConnecting) {
    return (
      <div className="bg-yellow-900/50 border border-yellow-500 rounded-lg p-3 mb-4">
        <div className="flex items-center gap-2 text-yellow-400">
          <div className="w-4 h-4 border-2 border-yellow-500 border-t-transparent rounded-full animate-spin"></div>
          <span className="font-medium">Connecting...</span>
        </div>
      </div>
    );
  }

  if (isWaitingForOpponent) {
    return (
      <div className="bg-blue-900/50 border border-blue-500 rounded-lg p-3 mb-4">
        <div className="flex items-center gap-2 text-blue-400">
          <div className="w-4 h-4 border-2 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
          <span className="font-medium">Waiting for opponent...</span>
        </div>
        <p className="text-sm text-blue-300 mt-1">Share your game ID with a friend</p>
      </div>
    );
  }

  if (isConnected) {
    return (
      <div className="bg-green-900/50 border border-green-500 rounded-lg p-3 mb-4">
        <div className="flex items-center gap-2 text-green-400">
          <div className="w-2 h-2 bg-green-500 rounded-full"></div>
          <span className="font-medium">Connected</span>
        </div>
      </div>
    );
  }

  return null;
}

export default ConnectionStatus;
