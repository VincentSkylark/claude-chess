package main

import (
	"log"
	"chess-game/internal/game"
	"chess-game/internal/multiplayer"
	"chess-game/internal/storage"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize database
	db, err := storage.InitDB("./chess.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create game manager
	gameManager := game.NewManager()

	// Create multiplayer hub
	hub := multiplayer.NewHub()
	go hub.Run()

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/game/new", gameManager.NewGame).Methods("POST")
	api.HandleFunc("/game/{id}", gameManager.GetGame).Methods("GET")
	api.HandleFunc("/game/{id}/move", gameManager.MakeMove).Methods("POST")
	api.HandleFunc("/game/{id}/undo", gameManager.UndoMove).Methods("POST")

	// WebSocket endpoint for multiplayer
	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		multiplayer.ServeWs(hub, w, r)
	})

	// CORS middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
