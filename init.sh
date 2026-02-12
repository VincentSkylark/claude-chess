#!/bin/bash

# Chess Game Development Environment Initializer
# This script sets up and starts the development environment

set -e

echo "=== Chess Game Development Environment ==="
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check if we're in the project root
if [ ! -f "features.json" ]; then
    echo -e "${RED}Error: Please run this script from the project root directory${NC}"
    exit 1
fi

# Function to check if a command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check dependencies
echo -e "${YELLOW}Checking dependencies...${NC}"

# Check Node.js
if command_exists node; then
    NODE_VERSION=$(node --version)
    echo -e "${GREEN}✓ Node.js installed: $NODE_VERSION${NC}"
else
    echo -e "${RED}✗ Node.js not installed. Please install Node.js 18+${NC}"
    exit 1
fi

# Check Go
if command_exists go; then
    GO_VERSION=$(go version)
    echo -e "${GREEN}✓ Go installed: $GO_VERSION${NC}"
else
    echo -e "${RED}✗ Go not installed. Please install Go 1.21+${NC}"
    exit 1
fi

# Check SQLite
if command_exists sqlite3; then
    SQLITE_VERSION=$(sqlite3 --version)
    echo -e "${GREEN}✓ SQLite installed: $SQLITE_VERSION${NC}"
else
    echo -e "${YELLOW}! SQLite not found (optional for database features)${NC}"
fi

echo ""

# Setup Frontend
echo -e "${YELLOW}Setting up Frontend...${NC}"
cd frontend

if [ ! -d "node_modules" ]; then
    echo "Installing frontend dependencies..."
    npm install
    echo -e "${GREEN}✓ Frontend dependencies installed${NC}"
else
    echo -e "${GREEN}✓ Frontend dependencies already installed${NC}"
fi

cd ..

# Setup Backend
echo -e "${YELLOW}Setting up Backend...${NC}"
cd backend

if [ ! -f "go.sum" ]; then
    echo "Downloading Go modules..."
    go mod download
    echo -e "${GREEN}✓ Backend dependencies installed${NC}"
else
    echo -e "${GREEN}✓ Backend dependencies already installed${NC}"
fi

cd ..

echo ""
echo -e "${GREEN}=== Setup Complete ===${NC}"
echo ""
echo "To start the development servers:"
echo ""
echo "  Terminal 1 (Backend):"
echo "    cd backend && go run cmd/server/main.go"
echo ""
echo "  Terminal 2 (Frontend):"
echo "    cd frontend && npm run dev"
echo ""
echo "Or run both in background:"
echo ""
echo "  ./start-dev.sh"
echo ""
echo "Frontend will be available at: http://localhost:3000"
echo "Backend API will be available at: http://localhost:8080"
echo ""
