#!/bin/bash

# Build script for Chess Game Application
# Builds both frontend and backend for production

set -e

echo "=========================================="
echo "Building Chess Game Application"
echo "=========================================="

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Create dist directory
mkdir -p dist

# Build Frontend
echo ""
echo "Building Frontend..."
echo "------------------------------------------"
cd frontend

# Install dependencies if needed
if [ ! -d "node_modules" ]; then
    echo "Installing frontend dependencies..."
    npm install
fi

# Build for production
echo "Running Vite build..."
npm run build

# Copy dist to root dist folder
cp -r dist ../dist/frontend

cd "$SCRIPT_DIR"
echo "Frontend build complete!"

# Build Backend
echo ""
echo "Building Backend..."
echo "------------------------------------------"
cd backend

# Set Go flags for production
export CGO_ENABLED=0
export GOOS=$(go env GOOS)
export GOARCH=$(go env GOARCH)

# Build the binary
echo "Compiling Go binary..."
go build -ldflags="-s -w" -o ../dist/chess-server ./cmd/server

cd "$SCRIPT_DIR"
echo "Backend build complete!"

# Summary
echo ""
echo "=========================================="
echo "Build Complete!"
echo "=========================================="
echo ""
echo "Output files:"
echo "  - dist/frontend/    (Frontend static files)"
echo "  - dist/chess-server (Backend binary)"
echo ""
echo "To run the application:"
echo "  1. Start backend: ./dist/chess-server"
echo "  2. Serve frontend with any static file server"
echo ""
