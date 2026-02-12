#!/bin/bash

# Chess Game - Claude Code Runner Script
# This script runs Claude Code iteratively to complete all features one by one

set -e

echo "=========================================="
echo "Chess Game - Claude Code Task Runner"
echo "=========================================="

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
WORKSPACE="$SCRIPT_DIR"

cd "$PROJECT_ROOT"

# Function to run initializer
run_init() {
    echo -e "${BLUE}Running INITIALIZER agent...${NC}"
    claude -p "Read and follow all instructions in the file: $WORKSPACE/prompts/initializer.md - Execute all tasks described in that file to initialize this Chess Game project. Create frontend/ and backend/ directories with proper structure."
}

# Function to run next feature
run_next() {
    echo -e "${BLUE}Running CODING agent for next feature...${NC}"
    claude -p "Read and follow all instructions in: $WORKSPACE/prompts/coding-agent.md - Then read $WORKSPACE/features.json to find the next incomplete feature (where passes is false) and implement it fully. Mark it as passes: true only after thorough testing. Commit your changes."
}

# Function to check if all features are complete
check_completion() {
    local passes=$(grep -o '"passes": true' "$WORKSPACE/features.json" | wc -l)
    local total=$(grep -o '"passes":' "$WORKSPACE/features.json" | wc -l)
    echo "$passes/$total"
}

# Function to get next incomplete feature
get_next_feature() {
    python3 -c "
import json
with open('$WORKSPACE/features.json', 'r') as f:
    data = json.load(f)
for feature in data['features']:
    if not feature['passes']:
        print(feature['id'])
        break
" 2>/dev/null || echo ""
}

# Main execution
main() {
    local mode="${1:-auto}"
    local max_iterations="${2:-20}"

    case "$mode" in
        init)
            run_init
            ;;

        next)
            run_next
            ;;

        auto)
            echo -e "${GREEN}Running in AUTO mode - will iterate through all features${NC}"

            # First, check if we need to initialize
            if [ ! -d "frontend" ] || [ ! -d "backend" ]; then
                echo -e "${YELLOW}Project not initialized. Running initializer...${NC}"
                run_init
            fi

            # Now iterate through features
            local iteration=0
            while [ $iteration -lt $max_iterations ]; do
                iteration=$((iteration + 1))

                local progress=$(check_completion)
                echo -e "${BLUE}Progress: $progress features complete${NC}"

                local next_feature=$(get_next_feature)
                if [ -z "$next_feature" ]; then
                    echo -e "${GREEN}=========================================="
                    echo "ALL FEATURES COMPLETE!"
                    echo "Progress: $progress"
                    echo "==========================================${NC}"
                    exit 0
                fi

                echo -e "${YELLOW}=========================================="
                echo "Iteration $iteration - Working on: $next_feature"
                echo "==========================================${NC}"

                run_next

                # Small pause between iterations
                sleep 2
            done

            echo -e "${YELLOW}Reached maximum iterations ($max_iterations)${NC}"
            echo -e "${YELLOW}Run again to continue${NC}"
            ;;

        status)
            echo -e "${GREEN}Feature Status:${NC}"
            local progress=$(check_completion)
            echo "Progress: $progress features complete"
            echo ""
            python3 -c "
import json
with open('$WORKSPACE/features.json', 'r') as f:
    data = json.load(f)
for f in data['features']:
    status = '✓' if f['passes'] else '○'
    print(f\"  {status} {f['id']}: {f['description'][:50]}...\")
" 2>/dev/null || cat "$WORKSPACE/features.json"
            ;;

        loop)
            # Continuous loop mode - runs until all features are complete
            echo -e "${GREEN}Running in CONTINUOUS LOOP mode${NC}"
            echo -e "${YELLOW}Press Ctrl+C to stop${NC}"

            while true; do
                local progress=$(check_completion)
                local next_feature=$(get_next_feature)

                if [ -z "$next_feature" ]; then
                    echo -e "${GREEN}ALL FEATURES COMPLETE! Progress: $progress${NC}"
                    exit 0
                fi

                echo -e "${BLUE}[$(date '+%Y-%m-%d %H:%M:%S')] Working on: $next_feature (Progress: $progress)${NC}"
                run_next

                sleep 5
            done
            ;;

        *)
            echo "Usage: $0 [init|next|auto|status|loop] [max_iterations]"
            echo ""
            echo "Commands:"
            echo "  init   - Run the initializer agent (first time setup)"
            echo "  next   - Run coding agent for next incomplete feature"
            echo "  auto   - Automatically iterate through all features (default)"
            echo "  status - Show current feature completion status"
            echo "  loop   - Run continuously until all features are complete"
            echo ""
            echo "Options:"
            echo "  max_iterations - Maximum number of iterations for auto mode (default: 20)"
            exit 1
            ;;
    esac
}

main "$@"
