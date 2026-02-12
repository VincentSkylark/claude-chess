import { useState } from 'react'
import './App.css'

function App() {
  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <header className="p-4 bg-gray-800 shadow-lg">
        <h1 className="text-3xl font-bold text-center">Chess Game</h1>
      </header>
      <main className="container mx-auto p-4">
        <div className="text-center text-gray-400 mt-8">
          <p className="text-xl">Welcome to Chess Game</p>
          <p className="mt-2">Select a game mode to start playing</p>
          <div className="mt-6 space-x-4">
            <button className="px-6 py-3 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold transition">
              Play vs AI
            </button>
            <button className="px-6 py-3 bg-green-600 hover:bg-green-700 rounded-lg font-semibold transition">
              Play vs Friend
            </button>
          </div>
        </div>
      </main>
    </div>
  )
}

export default App
