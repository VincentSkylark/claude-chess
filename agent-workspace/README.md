# Agent Workspace

A workspace for long-running autonomous coding agents, based on Anthropic's best practices for multi-context window workflows.

## Structure

```
agent-workspace/
├── prompts/
│   ├── initializer.md    # Prompt for the first session (environment setup)
│   └── coding-agent.md   # Prompt for all subsequent sessions
├── init.sh               # Script to start the development environment
├── features.json         # Comprehensive list of features to implement
├── claude-progress.txt   # Progress log across all sessions
└── README.md             # This file
```

## How It Works

### Two-Agent Pattern

1. **Initializer Agent** (First Session)
   - Sets up the project structure
   - Creates the feature list from requirements
   - Initializes git repository
   - Creates init.sh for running the dev environment

2. **Coding Agent** (All Subsequent Sessions)
   - Reads progress file and git logs to understand state
   - Works on ONE feature at a time
   - Tests end-to-end before marking features as passing
   - Commits changes and updates progress file

## Usage

### Starting a New Project

1. Fill in project details in `prompts/initializer.md`
2. Run Claude Code with the initializer prompt
3. The agent will set up the environment and create features.json

### Continuing Work

1. Run Claude Code with `prompts/coding-agent.md`
2. The agent will read progress, pick a feature, implement it
3. Progress is tracked in `claude-progress.txt` and git

## Key Principles

- **Incremental Progress**: One feature at a time
- **Clean State**: Always leave code ready for the next session
- **End-to-End Testing**: Verify features as a user would
- **Persistent Memory**: Use git + progress file to bridge sessions

## References

- [Claude Quickstarts](https://github.com/anthropics/claude-quickstarts)
- [Effective Harnesses for Long-Running Agents](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)

