#!/bin/bash
# init.sh - Chess Game Development Environment Startup Script
#
# This script starts the development environment for the chess game.
# Run this at the beginning of each coding session.
#
# Usage: ./init.sh [frontend|backend|all]

set -e

echo "=========================================="
echo "Chess Game - Development Environment"
echo "=========================================="

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# Check if frontend exists
if [ -d "frontend" ]; then
    echo -e "${GREEN}[OK] Frontend directory found${NC}"
else
    echo -e "${YELLOW}[WARN] Frontend directory not found. Run initializer first.${NC}"
fi

# Check if backend exists
if [ -d "backend" ]; then
    echo -e "${GREEN}[OK] Backend directory found${NC}"
else
    echo -e "${YELLOW}[WARN] Backend directory not found. Run initializer first.${NC}"
fi

# Function to start frontend
start_frontend() {
    echo -e "${GREEN}[START] Starting frontend development server...${NC}"
    cd "$PROJECT_ROOT/frontend"
    if [ -f "package.json" ]; then
        # Check if node_modules exists
        if [ ! -d "node_modules" ]; then
            echo "[INFO] Installing frontend dependencies..."
            npm install
        fi
        npm run dev &
        echo "[INFO] Frontend running on http://localhost:5173"
    else
        echo -e "${YELLOW}[WARN] Frontend not initialized yet${NC}"
    fi
    cd "$PROJECT_ROOT"
}

# Function to start backend
start_backend() {
    echo -e "${GREEN}[START] Starting backend server...${NC}"
    cd "$PROJECT_ROOT/backend"
    if [ -f "go.mod" ]; then
        # Download dependencies if needed
        go mod download
        go run ./cmd/server &
        echo "[INFO] Backend running on http://localhost:8080"
    else
        echo -e "${YELLOW}[WARN] Backend not initialized yet${NC}"
    fi
    cd "$PROJECT_ROOT"
}

# Check for command line arguments
case "${1:-all}" in
    frontend)
        start_frontend
        wait
        ;;
    backend)
        start_backend
        wait
        ;;
    all)
        start_backend
        start_frontend
        wait
        ;;
    *)
        echo "Usage: $0 [frontend|backend|all]"
        exit 1
        ;;
esac

echo ""
echo "=========================================="
echo "[READY] Development environment is ready!"
echo "Frontend: http://localhost:5173"
echo "Backend:  http://localhost:8080"
echo "=========================================="
