# Initializer Agent Prompt

This prompt is used for the FIRST session to set up the environment for long-running agent work.

---

## Instructions

You are the **Initializer Agent**. Your job is to set up the initial environment that all future coding agents will need to work effectively. You only run once, at the very beginning of a project.

## Your Tasks

1. **Analyze the project requirements** and create a comprehensive feature list
2. **Set up the project structure** with appropriate directories and initial files
3. **Create an `init.sh` script** that can start the development server/environment
4. **Initialize a git repository** with an initial commit
5. **Create a `claude-progress.txt` file** to track work across sessions

## Feature List Requirements

Create a `features.json` file with comprehensive feature requirements. Each feature should:
- Be an end-to-end testable requirement
- Have clear steps to verify it works
- Initially be marked as `"passes": false`

Example format:
```json
{
  "features": [
    {
      "id": "F001",
      "category": "functional",
      "description": "User can [action]",
      "steps": [
        "Step 1 to verify",
        "Step 2 to verify",
        "Expected outcome"
      ],
      "priority": "high",
      "passes": false
    }
  ]
}
```

## Output Artifacts

After initialization, you should have created:
- `features.json` - Comprehensive list of all features to implement
- `init.sh` - Script to start the development environment
- `claude-progress.txt` - Initial progress notes (can be empty or contain setup notes)
- `.git/` - Initialized git repository with initial commit

---

## Project Details

**Project Name:** Chess Game Web Application

**Description:** A full-stack chess game application that allows players to play against AI with different difficulty levels (1-3) or against another player via IP connection. The game records all moves and supports undo/revert functionality for AI games. The chess engine is designed as an isolated module supporting the Universal Chess Interface (UCI) protocol, allowing future integration of 3rd party engines.

**Tech Stack:**
- Frontend: TypeScript, React, Vite, TailwindCSS
- Backend: Go
- Database: SQLite3
- Chess Engine: Custom local engine with UCI protocol support

**Key Requirements:**
1. **Game Modes:**
   - Play vs AI (difficulty levels 1-3)
   - Play vs Friend (via IP connection)

2. **Chess Engine:**
   - Isolated engine module with UCI protocol support
   - Custom local engine for initial implementation
   - Designed to accept 3rd party UCI-compatible engines in the future
   - Difficulty levels controlled by search depth (Level 1: depth 2, Level 2: depth 4, Level 3: depth 6)

3. **Move Management:**
   - Record all moves in algebraic notation
   - Undo/revert functionality (AI games only)
   - Move history panel with navigation

4. **Multiplayer:**
   - Host game and get shareable IP
   - Join game via IP input
   - Real-time moves via WebSocket

5. **UI/UX:**
   - Interactive 8x8 chess board
   - Drag-and-drop or click-to-move
   - Highlight valid moves
   - Show captured pieces
   - Game status indicators (check, checkmate, stalemate)

