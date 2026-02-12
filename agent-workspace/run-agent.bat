@echo off
REM run-agent.bat - Chess Game Claude Code Task Runner (Windows)
REM
REM This script runs Claude Code iteratively to complete all features one by one
REM
REM Usage: run-agent.bat [init|next|auto|status|loop] [max_iterations]

setlocal enabledelayedexpansion

echo ==========================================
echo Chess Game - Claude Code Task Runner
echo ==========================================

REM Get the script directory
set "SCRIPT_DIR=%~dp0"
set "PROJECT_ROOT=%SCRIPT_DIR%.."
set "WORKSPACE=%SCRIPT_DIR%"

cd /d "%PROJECT_ROOT%"

REM Parse command line arguments
set "MODE=%1"
set "MAX_ITERATIONS=%2"
if "%MODE%"=="" set "MODE=auto"
if "%MAX_ITERATIONS%"=="" set "MAX_ITERATIONS=20"

REM Check for claude command
where claude >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Claude Code CLI not found. Please install it first.
    echo Visit: https://github.com/anthropics/claude-code
    exit /b 1
)

if "%MODE%"=="init" goto :init
if "%MODE%"=="next" goto :next
if "%MODE%"=="auto" goto :auto
if "%MODE%"=="status" goto :status
if "%MODE%"=="loop" goto :loop
goto :usage

:init
echo [INFO] Running INITIALIZER agent...
echo.
echo ========================================
echo INSTRUCTIONS FOR CLAUDE CODE:
echo ========================================
echo You are the INITIALIZER AGENT for the Chess Game project.
echo.
echo Read the initializer prompt at:
echo   %WORKSPACE%prompts\initializer.md
echo.
echo Then execute the instructions in that prompt to set up the project.
echo ========================================
echo.
claude -p "Read and follow all instructions in the file: %WORKSPACE%prompts\initializer.md - Execute all tasks described in that file to initialize this Chess Game project."
goto :end

:next
echo [INFO] Running CODING agent for next feature...
echo.
echo ========================================
echo INSTRUCTIONS FOR CLAUDE CODE:
echo ========================================
echo You are the CODING AGENT for the Chess Game project.
echo.
echo Read the coding agent prompt at:
echo   %WORKSPACE%prompts\coding-agent.md
echo.
echo Read the features list at:
echo   %WORKSPACE%features.json
echo.
echo Pick the next incomplete feature (passes: false) and implement it.
echo ========================================
echo.
claude -p "Read and follow all instructions in: %WORKSPACE%prompts\coding-agent.md - Then read %WORKSPACE%features.json to find the next incomplete feature and implement it. Mark it as passes: true only after thorough testing."
goto :end

:auto
echo [INFO] Running in AUTO mode - will iterate through all features

REM Check if we need to initialize
if not exist "frontend" (
    echo [WARN] Project not initialized. Running initializer...
    call :run_init
)

REM Iterate through features
set /a ITERATION=0
:auto_loop
set /a ITERATION+=1
if %ITERATION% gtr %MAX_ITERATIONS% (
    echo [WARN] Reached maximum iterations (%MAX_ITERATIONS%)
    echo [WARN] Run again to continue
    goto :end
)

echo ==========================================
echo Iteration %ITERATION% - Working on next feature
echo ==========================================

call :run_next

REM Small pause between iterations
timeout /t 2 /nobreak >nul
goto :auto_loop

:run_init
claude -p "Read and follow all instructions in the file: %WORKSPACE%prompts\initializer.md - Execute all tasks described in that file to initialize this Chess Game project. Create frontend/ and backend/ directories with proper structure."
exit /b

:run_next
claude -p "Read and follow all instructions in: %WORKSPACE%prompts\coding-agent.md - Then read %WORKSPACE%features.json to find the next incomplete feature (where passes is false) and implement it fully. Mark it as passes: true only after thorough testing. Commit your changes."
exit /b

:status
echo [INFO] Feature Status:
echo.
type "%WORKSPACE%features.json"
goto :end

:loop
echo [INFO] Running in CONTINUOUS LOOP mode
echo [WARN] Press Ctrl+C to stop

:loop_iter
echo [%date% %time%] Working on next feature...
call :run_next
timeout /t 5 /nobreak >nul
goto :loop_iter

:usage
echo Usage: %0 [init^|next^|auto^|status^|loop] [max_iterations]
echo.
echo Commands:
echo   init   - Run the initializer agent (first time setup)
echo   next   - Run coding agent for next incomplete feature
echo   auto   - Automatically iterate through all features (default)
echo   status - Show current feature completion status
echo   loop   - Run continuously until all features are complete
echo.
echo Options:
echo   max_iterations - Maximum number of iterations for auto mode (default: 20)
exit /b 1

:end
echo.
echo ==========================================
echo Task runner complete
echo ==========================================
