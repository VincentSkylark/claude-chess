# Chess Game Web Application

A full-stack chess game application supporting AI opponents and multiplayer via IP, with move recording and undo functionality.

## Tech Stack

- **Frontend**: TypeScript, React, Vite, TailwindCSS
- **Backend**: Go
- **Database**: SQLite3
- **Chess Engine**: Custom local engine with UCI protocol support

## Features

- Play against AI with 3 difficulty levels
- Real-time multiplayer via WebSocket
- Move history with undo capability
- Chess board with drag-and-drop support
- Game status indicators (check, checkmate, stalemate)
- Captured pieces display

## Quick Start

### Prerequisites

- Node.js 18+
- Go 1.21+
- SQLite3

### Development Mode

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd claude-chess
   ```

2. **Start Backend**
   ```bash
   cd backend
   go mod download
   go run ./cmd/server
   ```
   The backend will run on `http://localhost:8080`

3. **Start Frontend** (in a new terminal)
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   The frontend will run on `http://localhost:3000`

4. **Open in browser**
   Navigate to `http://localhost:3000`

### Using the convenience script (Linux/macOS)

```bash
./start-dev.sh
```

## Production Build

### Using Build Scripts

**Linux/macOS:**
```bash
chmod +x build.sh
./build.sh
```

**Windows:**
```cmd
build.bat
```

This will create:
- `dist/frontend/` - Static frontend files
- `dist/chess-server` (or `dist/chess-server.exe` on Windows) - Backend binary

### Running Production Build

1. **Start the backend:**
   ```bash
   ./dist/chess-server
   ```

2. **Serve the frontend:**
   Use any static file server to serve `dist/frontend/`:
   ```bash
   # Using serve (npm install -g serve)
   serve -s dist/frontend -l 3000

   # Using nginx
   # Copy dist/frontend to your nginx html directory
   ```

## Docker Deployment

### Build and Run with Docker

```bash
# Build the image
docker build -t chess-game .

# Run the container
docker run -p 8080:8080 chess-game
```

### Using Docker Compose

```bash
# Build and start
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

The application will be available at `http://localhost:8080`

## API Endpoints

### REST API

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/games` | Create a new game |
| GET | `/api/games/:id` | Get game state |
| POST | `/api/games/:id/move` | Make a move |
| POST | `/api/games/:id/undo` | Undo last move(s) |
| GET | `/health` | Health check |

### WebSocket

| Endpoint | Description |
|----------|-------------|
| `/ws?game={gameId}` | Real-time multiplayer connection |

## Project Structure

```
claude-chess/
├── frontend/                # React + Vite + TypeScript
│   ├── src/
│   │   ├── components/      # React components
│   │   │   ├── Board/       # Chess board component
│   │   │   ├── Pieces/      # Chess piece components
│   │   │   ├── GameInfo/    # Game status, turn indicator
│   │   │   ├── MoveHistory/ # Move list with undo
│   │   │   └── Menu/        # Game mode selection
│   │   ├── hooks/           # Custom React hooks
│   │   ├── services/        # API and WebSocket clients
│   │   ├── types/           # TypeScript type definitions
│   │   └── utils/           # Helper functions
│   ├── package.json
│   └── vite.config.ts
│
├── backend/                 # Go server
│   ├── cmd/
│   │   └── server/          # Main entry point
│   ├── internal/
│   │   ├── game/            # Game logic and state
│   │   ├── engine/          # Chess engine abstraction
│   │   ├── multiplayer/     # WebSocket handling
│   │   └── storage/         # SQLite3 database layer
│   ├── go.mod
│   └── go.sum
│
├── build.sh                 # Build script (Linux/macOS)
├── build.bat                # Build script (Windows)
├── Dockerfile               # Docker configuration
├── docker-compose.yml       # Docker Compose configuration
└── README.md                # This file
```

## AI Difficulty Levels

| Level | Name | Search Depth | Description |
|-------|------|--------------|-------------|
| 1 | Beginner | 2 | Perfect for learning |
| 2 | Intermediate | 4 | A fair challenge |
| 3 | Advanced | 6 | Expert level |

## Database Schema

The application uses SQLite3 with the following tables:

- **games**: Stores game sessions (id, mode, difficulty, status, FEN, timestamps)
- **moves**: Records all moves with FEN before/after
- **players**: Tracks players in multiplayer games

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `GIN_MODE` | `debug` | Gin framework mode (`release` for production) |

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License.
