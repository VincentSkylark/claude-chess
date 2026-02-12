interface AIThinkingIndicatorProps {
  isVisible: boolean;
}

export function AIThinkingIndicator({ isVisible }: AIThinkingIndicatorProps) {
  if (!isVisible) return null;

  return (
    <div className="fixed inset-0 flex items-center justify-center pointer-events-none z-50">
      <div className="bg-gray-900/90 border border-blue-500 rounded-lg px-6 py-4 shadow-2xl">
        <div className="flex items-center gap-3">
          {/* Spinning animation */}
          <div className="relative w-6 h-6">
            <div className="absolute inset-0 border-2 border-blue-500/30 rounded-full"></div>
            <div className="absolute inset-0 border-2 border-transparent border-t-blue-500 rounded-full animate-spin"></div>
          </div>
          <span className="text-blue-400 font-medium">AI is thinking...</span>
        </div>
      </div>
    </div>
  );
}

export default AIThinkingIndicator;
