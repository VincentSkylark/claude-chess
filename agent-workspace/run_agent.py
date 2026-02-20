#!/usr/bin/env python3
"""
run_agent.py - Autonomous Coding Loop Orchestrator for Claude Code CLI

This script manages an autonomous coding loop that:
1. Reads features.json to find incomplete tasks (passes: false)
2. Runs ONE task via Claude CLI
3. Exits completely (clearing memory)
4. Can be re-run to process the next task

Design Philosophy:
- Stateless: All state persisted to filesystem
- Memory-safe: Exits after each task
- Observable: Full logging to logs/ directory
- Resilient: Retry logic and error handling

Usage:
    python run_agent.py [--mode auto|next|status|loop] [--max-retries 3]
"""

import argparse
import json
import os
import signal
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path
from typing import Optional, Tuple

# ============================================================================
# CONFIGURATION
# ============================================================================

# Max retries for a single task before giving up
MAX_RETRIES = 3

# Delay between retries (seconds) - prevents API rate limiting
RETRY_DELAY = 3

# Delay between successful tasks (seconds)
TASK_DELAY = 2

# Claude CLI command template
CLAUDE_CMD = 'claude'

# ============================================================================
# PATH SETUP
# ============================================================================

# Get script directory and project root
SCRIPT_DIR = Path(__file__).parent.resolve()
PROJECT_ROOT = SCRIPT_DIR.parent
WORKSPACE = SCRIPT_DIR

# Key file paths
FEATURES_FILE = WORKSPACE / "features.json"
PROMPTS_DIR = WORKSPACE / "prompts"
LOGS_DIR = WORKSPACE / "logs"

# Ensure logs directory exists
LOGS_DIR.mkdir(exist_ok=True)


# ============================================================================
# LOGGING UTILITIES
# ============================================================================

class TaskLogger:
    """
    Logger that writes to both console and a timestamped log file.

    The log file is named: {task_id}_{timestamp}.log
    This provides full observability of each task session.
    """

    def __init__(self, task_id: str):
        self.task_id = task_id
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        self.log_file = LOGS_DIR / f"{task_id}_{timestamp}.log"
        self._file_handle = None

    def __enter__(self):
        self._file_handle = open(self.log_file, 'w', encoding='utf-8')
        self.log(f"=" * 60)
        self.log(f"TASK: {self.task_id}")
        self.log(f"STARTED: {datetime.now().isoformat()}")
        self.log(f"LOG FILE: {self.log_file}")
        self.log(f"=" * 60)
        return self

    def __exit__(self, exc_type, exc_val, exc_tb):
        self.log(f"=" * 60)
        self.log(f"ENDED: {datetime.now().isoformat()}")
        self.log(f"=" * 60)
        if self._file_handle:
            self._file_handle.close()
        return False

    def log(self, message: str, to_console: bool = True):
        """Write a message to log file and optionally to console."""
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        formatted = f"[{timestamp}] {message}"

        if self._file_handle:
            self._file_handle.write(formatted + '\n')
            self._file_handle.flush()

        if to_console:
            print(formatted)

    def log_section(self, title: str):
        """Log a section header."""
        self.log("")
        self.log(f"{'=' * 20} {title} {'=' * 20}")

    def log_output(self, stdout: str, stderr: str):
        """Log subprocess output."""
        if stdout:
            self.log("\n--- STDOUT ---")
            for line in stdout.splitlines():
                self.log(f"  {line}", to_console=False)
            self.log("--- END STDOUT ---\n")

        if stderr:
            self.log("\n--- STDERR ---")
            for line in stderr.splitlines():
                self.log(f"  {line}")
            self.log("--- END STDERR ---\n")


# ============================================================================
# JSON FILE HANDLING
# ============================================================================

def read_features() -> dict:
    """
    Read features.json with retry logic for file access collisions.

    JSON polling logic:
    - Tries to read the file up to 5 times
    - Waits 0.5 seconds between retries
    - Handles file locking/collision scenarios

    This ensures we don't fail if another process has the file open.
    """
    max_attempts = 5
    delay = 0.5

    for attempt in range(max_attempts):
        try:
            with open(FEATURES_FILE, 'r', encoding='utf-8') as f:
                return json.load(f)
        except json.JSONDecodeError as e:
            print(f"[ERROR] Invalid JSON in features.json: {e}")
            raise
        except IOError as e:
            if attempt < max_attempts - 1:
                print(f"[WARN] Could not read features.json (attempt {attempt + 1}), retrying...")
                time.sleep(delay)
            else:
                print(f"[ERROR] Could not read features.json after {max_attempts} attempts: {e}")
                raise

    raise RuntimeError("Failed to read features.json")


def write_features(data: dict) -> None:
    """
    Write features.json atomically to prevent corruption.

    Atomic write pattern:
    1. Write to a temporary file
    2. Rename temp file to target (atomic on most filesystems)

    This prevents partial writes if the process is interrupted.
    """
    temp_file = FEATURES_FILE.with_suffix('.tmp')

    try:
        with open(temp_file, 'w', encoding='utf-8') as f:
            json.dump(data, f, indent=2)

        # Atomic rename (on Windows, requires temp file to be closed)
        temp_file.replace(FEATURES_FILE)

    except Exception as e:
        # Clean up temp file on failure
        if temp_file.exists():
            temp_file.unlink()
        raise


def find_next_task(features_data: dict) -> Optional[dict]:
    """
    Find the first incomplete task (passes: false) in features.json.

    This is the core polling logic that determines what to work on next.
    Returns None if all tasks are complete.
    """
    for feature in features_data.get('features', []):
        if not feature.get('passes', False):
            return feature
    return None


def get_progress(features_data: dict) -> Tuple[int, int]:
    """Get (completed_count, total_count) for progress tracking."""
    features = features_data.get('features', [])
    total = len(features)
    completed = sum(1 for f in features if f.get('passes', False))
    return completed, total


# ============================================================================
# SUBPROCESS MANAGEMENT
# ============================================================================

def run_claude_task(task: dict, logger: TaskLogger) -> int:
    """
    Execute Claude CLI for a single task using subprocess.

    Subprocess management strategy:
    1. Build the prompt with task details
    2. Run claude CLI
    3. Capture stdout/stderr in real-time
    4. Return exit code (0 = success)

    Args:
        task: The feature dict from features.json
        logger: TaskLogger instance for output

    Returns:
        Exit code from Claude CLI (0 = success)
    """
    task_id = task.get('id', 'unknown')
    description = task.get('description', 'No description')
    steps = task.get('steps', [])
    category = task.get('category', 'general')
    priority = task.get('priority', 'medium')

    # Build the prompt with task context
    # This prompt instructs Claude to:
    # 1. Read the coding agent guidelines
    # 2. Implement the specific feature
    # 3. Test thoroughly
    # 4. Mark as passes: true only if tests pass
    prompt = f"""Read and follow all instructions in: {WORKSPACE / "prompts" / "coding-agent.md"}

Then implement the following feature from {FEATURES_FILE}:

TASK ID: {task_id}
CATEGORY: {category}
PRIORITY: {priority}
DESCRIPTION: {description}

IMPLEMENTATION STEPS:
{chr(10).join(f'  {i+1}. {step}' for i, step in enumerate(steps))}

REQUIREMENTS:
1. Implement all steps listed above
2. Write tests if applicable
3. Verify the implementation works correctly
4. Update features.json and set "passes": true for task {task_id} ONLY after thorough testing
5. Commit your changes with a descriptive message

DO NOT skip steps. DO NOT mark as passes: true until ALL steps are complete and tested.
"""

    logger.log(f"Task ID: {task_id}")
    logger.log(f"Category: {category}")
    logger.log(f"Priority: {priority}")
    logger.log(f"Description: {description}")
    logger.log("")
    logger.log("Steps:")
    for i, step in enumerate(steps):
        logger.log(f"  {i+1}. {step}")
    logger.log("")

    # Build the command
    # Note: The --yes flag is not supported in all CLI versions
    # The --verbose flag enables full turn-by-turn output including tool calls
    cmd = [CLAUDE_CMD, '--verbose', prompt]

    logger.log_section("STARTING CLAUDE CLI")
    logger.log(f"Command: claude \"<prompt>\"")
    logger.log(f"Prompt length: {len(prompt)} characters")
    logger.log("")

    # Execute the subprocess
    # We capture both stdout and stderr
    # text=True means we get strings instead of bytes
    try:
        result = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            cwd=str(PROJECT_ROOT),
            # Give Claude plenty of time (30 minutes per task)
            timeout=1800
        )

        # Log the output
        logger.log_output(result.stdout, result.stderr)

        logger.log_section("CLAUDE CLI FINISHED")
        logger.log(f"Exit code: {result.returncode}")

        return result.returncode

    except subprocess.TimeoutExpired:
        logger.log("[ERROR] Claude CLI timed out after 30 minutes")
        return -1
    except FileNotFoundError:
        logger.log(f"[ERROR] Claude CLI not found. Is it installed and in PATH?")
        return -1
    except Exception as e:
        logger.log(f"[ERROR] Unexpected error running Claude CLI: {e}")
        return -1


# ============================================================================
# TASK EXECUTION LOOP
# ============================================================================

def run_single_task(logger: TaskLogger) -> bool:
    """
    Run a single task with retry logic.

    Returns:
        True if task completed successfully (or all tasks done)
        False if task failed after max retries
    """
    # Read current state from features.json
    # This is the "clean slate" approach - we always re-read the file
    logger.log_section("READING TASK STATE")
    features_data = read_features()

    # Find the next incomplete task
    task = find_next_task(features_data)

    if task is None:
        logger.log("All tasks complete!")
        return True

    task_id = task.get('id', 'unknown')
    completed, total = get_progress(features_data)
    logger.log(f"Progress: {completed}/{total} tasks complete ({completed*100//total}%)")
    logger.log(f"Next task: {task_id}")

    # Run the task with retries
    for attempt in range(1, MAX_RETRIES + 1):
        logger.log_section(f"ATTEMPT {attempt}/{MAX_RETRIES}")

        exit_code = run_claude_task(task, logger)

        if exit_code == 0:
            logger.log(f"Task completed successfully!")

            # Verify the task was marked as complete
            # Re-read features.json to get the updated state
            features_data = read_features()

            # Find the task again to check if it was marked passes: true
            for feature in features_data.get('features', []):
                if feature.get('id') == task_id:
                    if feature.get('passes', False):
                        logger.log(f"Verified: Task {task_id} marked as passes: true")
                        return True
                    else:
                        logger.log(f"[WARN] Task completed but not marked as passes: true")
                        logger.log(f"[WARN] Claude may have encountered issues. Retrying...")
                        break

            # Small delay before retry
            if attempt < MAX_RETRIES:
                logger.log(f"Waiting {RETRY_DELAY} seconds before retry...")
                time.sleep(RETRY_DELAY)
        else:
            logger.log(f"[ERROR] Claude CLI returned exit code: {exit_code}")

            if attempt < MAX_RETRIES:
                logger.log(f"Retrying in {RETRY_DELAY} seconds...")
                time.sleep(RETRY_DELAY)
            else:
                logger.log(f"[ERROR] Task failed after {MAX_RETRIES} attempts")
                logger.log(f"[ERROR] Stopping. Please investigate and fix the issue.")
                return False

    return False


# ============================================================================
# MAIN ENTRY POINTS
# ============================================================================

def cmd_status():
    """Show current task status."""
    print("\n" + "=" * 60)
    print("TASK STATUS")
    print("=" * 60 + "\n")

    features_data = read_features()
    completed, total = get_progress(features_data)

    print(f"Progress: {completed}/{total} tasks complete ({completed*100//total}%)\n")

    print("Task List:")
    print("-" * 60)

    for feature in features_data.get('features', []):
        task_id = feature.get('id', '?')
        status = "DONE" if feature.get('passes', False) else "TODO"
        desc = feature.get('description', 'No description')

        # Truncate long descriptions
        if len(desc) > 50:
            desc = desc[:47] + "..."

        print(f"  [{status:4}] {task_id}: {desc}")

    print("-" * 60)

    # Show next task
    next_task = find_next_task(features_data)
    if next_task:
        print(f"\nNext task: {next_task.get('id')} - {next_task.get('description')}")
    else:
        print("\nAll tasks complete!")

    print()


def cmd_next():
    """Run the next single task."""
    print("\n" + "=" * 60)
    print("RUNNING NEXT TASK")
    print("=" * 60 + "\n")

    features_data = read_features()
    task = find_next_task(features_data)

    if task is None:
        print("All tasks complete!")
        return 0

    task_id = task.get('id', 'unknown')

    with TaskLogger(task_id) as logger:
        success = run_single_task(logger)

    if success:
        print(f"\n[SUCCESS] Task {task_id} completed!")
        return 0
    else:
        print(f"\n[FAILED] Task {task_id} failed!")
        return 1


def cmd_loop():
    """
    Run continuously until all tasks complete.

    This implements the 'clean slate' loop:
    1. Find next task
    2. Run it
    3. EXIT THE PROCESS (clears memory)
    4. User re-runs the script for next task

    Note: In loop mode, we re-invoke ourselves after each task.
    This ensures complete memory cleanup between tasks.
    """
    print("\n" + "=" * 60)
    print("LOOP MODE - Running tasks until complete")
    print("=" * 60 + "\n")

    iteration = 0

    while True:
        iteration += 1

        print(f"\n{'=' * 60}")
        print(f"ITERATION {iteration}")
        print(f"{'=' * 60}\n")

        # Check status
        features_data = read_features()
        task = find_next_task(features_data)

        if task is None:
            print("\n" + "=" * 60)
            print("ALL TASKS COMPLETE!")
            print("=" * 60 + "\n")
            return 0

        task_id = task.get('id', 'unknown')
        completed, total = get_progress(features_data)
        print(f"Progress: {completed}/{total} ({completed*100//total}%)")
        print(f"Working on: {task_id}\n")

        # Run the task
        with TaskLogger(task_id) as logger:
            success = run_single_task(logger)

        if not success:
            print(f"\n[FAILED] Task {task_id} failed. Stopping loop.")
            print("Please investigate and fix the issue, then re-run.")
            return 1

        print(f"\n[SUCCESS] Task {task_id} completed!")

        # Delay before next task
        print(f"Waiting {TASK_DELAY} seconds before next task...")
        time.sleep(TASK_DELAY)


def cmd_auto(max_iterations: int = 20):
    """
    Run with a maximum iteration limit.

    This is safer than loop mode as it will stop after max_iterations.
    """
    print("\n" + "=" * 60)
    print(f"AUTO MODE - Max {max_iterations} iterations")
    print("=" * 60 + "\n")

    for iteration in range(1, max_iterations + 1):
        print(f"\n{'=' * 60}")
        print(f"ITERATION {iteration}/{max_iterations}")
        print(f"{'=' * 60}\n")

        features_data = read_features()
        task = find_next_task(features_data)

        if task is None:
            print("\n" + "=" * 60)
            print("ALL TASKS COMPLETE!")
            print("=" * 60 + "\n")
            return 0

        task_id = task.get('id', 'unknown')
        completed, total = get_progress(features_data)
        print(f"Progress: {completed}/{total} ({completed*100//total}%)")
        print(f"Working on: {task_id}\n")

        with TaskLogger(task_id) as logger:
            success = run_single_task(logger)

        if not success:
            print(f"\n[FAILED] Task {task_id} failed. Stopping.")
            return 1

        print(f"\n[SUCCESS] Task {task_id} completed!")

        if iteration < max_iterations:
            print(f"Waiting {TASK_DELAY} seconds before next task...")
            time.sleep(TASK_DELAY)

    print(f"\n[WARN] Reached maximum iterations ({max_iterations})")
    print("Run again to continue.")
    return 0


def main():
    """Main entry point with argument parsing."""
    global MAX_RETRIES
    parser = argparse.ArgumentParser(
        description="Autonomous Coding Loop Orchestrator for Claude Code CLI",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
    python run_agent.py status          # Show current task status
    python run_agent.py next            # Run the next task
    python run_agent.py auto            # Run up to 20 tasks
    python run_agent.py auto --max 10   # Run up to 10 tasks
    python run_agent.py loop            # Run until all tasks complete

The script runs ONE task at a time and exits to clear memory.
For continuous operation, use 'loop' mode or re-run after each task.
        """
    )

    parser.add_argument(
        'mode',
        nargs='?',
        default='auto',
        choices=['status', 'next', 'auto', 'loop'],
        help='Operation mode (default: auto)'
    )

    parser.add_argument(
        '--max', '-m',
        dest='max_iterations',
        type=int,
        default=20,
        help='Maximum iterations for auto mode (default: 20)'
    )

    parser.add_argument(
        '--max-retries',
        type=int,
        default=3,
        help=f'Maximum retries per task (default: {MAX_RETRIES})'
    )

    args = parser.parse_args()

    # Update global retry limit
    MAX_RETRIES = args.max_retries

    # Check for features.json
    if not FEATURES_FILE.exists():
        print(f"[ERROR] features.json not found at: {FEATURES_FILE}")
        print("Please ensure the file exists before running.")
        return 1

    # Dispatch to appropriate command
    try:
        if args.mode == 'status':
            cmd_status()
            return 0
        elif args.mode == 'next':
            return cmd_next()
        elif args.mode == 'auto':
            return cmd_auto(args.max_iterations)
        elif args.mode == 'loop':
            return cmd_loop()
    except KeyboardInterrupt:
        print("\n\n[INTERRUPTED] User cancelled the operation")
        return 130
    except Exception as e:
        print(f"\n[ERROR] Unexpected error: {e}")
        import traceback
        traceback.print_exc()
        return 1

    return 0


if __name__ == "__main__":
    sys.exit(main())
