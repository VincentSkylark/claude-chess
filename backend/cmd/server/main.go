package main

import (
	"log"
	"net/http"

	"chess-game/internal/game"
	"chess-game/internal/multiplayer"
	"chess-game/internal/storage"

	"github.com/gorilla/mux"
)

// CORS middleware to handle cross-origin requests
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers for all responses
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// Initialize database
	db, err := storage.InitDB("./chess.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create game manager with database
	gameManager := game.NewManager(db)

	// Create multiplayer hub
	hub := multiplayer.NewHub()
	go hub.Run()

	// Setup router with CORS middleware
	r := mux.NewRouter()

	// Apply CORS middleware first
	r.Use(corsMiddleware)

	// API routes - matching specification /api/games/:id
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/games", gameManager.NewGame).Methods("POST", "OPTIONS")
	api.HandleFunc("/games/{id}", gameManager.GetGame).Methods("GET", "OPTIONS")
	api.HandleFunc("/games/{id}/move", gameManager.MakeMove).Methods("POST", "OPTIONS")
	api.HandleFunc("/games/{id}/undo", gameManager.UndoMove).Methods("POST", "OPTIONS")

	// WebSocket endpoint for multiplayer
	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		multiplayer.ServeWs(hub, w, r)
	})

	// Health check endpoint
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
