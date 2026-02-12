@echo off
REM init.bat - Chess Game Development Environment Startup Script (Windows)
REM
REM This script starts the development environment for the chess game.
REM Run this at the beginning of each coding session.
REM
REM Usage: init.bat [frontend|backend|all]

setlocal enabledelayedexpansion

echo ==========================================
echo Chess Game - Development Environment
echo ==========================================

REM Get the script directory
set "SCRIPT_DIR=%~dp0"
set "PROJECT_ROOT=%SCRIPT_DIR%.."

cd /d "%PROJECT_ROOT%"

REM Check if frontend exists
if exist "frontend" (
    echo [OK] Frontend directory found
) else (
    echo [WARN] Frontend directory not found. Run initializer first.
)

REM Check if backend exists
if exist "backend" (
    echo [OK] Backend directory found
) else (
    echo [WARN] Backend directory not found. Run initializer first.
)

REM Parse command line argument
set "MODE=%1"
if "%MODE%"=="" set "MODE=all"

if "%MODE%"=="frontend" goto :frontend
if "%MODE%"=="backend" goto :backend
if "%MODE%"=="all" goto :all
goto :usage

:frontend
echo [START] Starting frontend development server...
cd /d "%PROJECT_ROOT%\frontend"
if exist "package.json" (
    if not exist "node_modules" (
        echo [INFO] Installing frontend dependencies...
        call npm install
    )
    start "" cmd /c "npm run dev"
    echo [INFO] Frontend running on http://localhost:5173
) else (
    echo [WARN] Frontend not initialized yet
)
cd /d "%PROJECT_ROOT%"
goto :end

:backend
echo [START] Starting backend server...
cd /d "%PROJECT_ROOT%\backend"
if exist "go.mod" (
    go mod download
    start "" cmd /c "go run ./cmd/server"
    echo [INFO] Backend running on http://localhost:8080
) else (
    echo [WARN] Backend not initialized yet
)
cd /d "%PROJECT_ROOT%"
goto :end

:all
echo [START] Starting all servers...

REM Start backend
cd /d "%PROJECT_ROOT%\backend"
if exist "go.mod" (
    go mod download
    start "" cmd /c "go run ./cmd/server"
    echo [INFO] Backend running on http://localhost:8080
) else (
    echo [WARN] Backend not initialized yet
)

REM Start frontend
cd /d "%PROJECT_ROOT%\frontend"
if exist "package.json" (
    if not exist "node_modules" (
        echo [INFO] Installing frontend dependencies...
        call npm install
    )
    start "" cmd /c "npm run dev"
    echo [INFO] Frontend running on http://localhost:5173
) else (
    echo [WARN] Frontend not initialized yet
)

cd /d "%PROJECT_ROOT%"
goto :end

:usage
echo Usage: %0 [frontend^|backend^|all]
exit /b 1

:end
echo.
echo ==========================================
echo [READY] Development environment is ready!
echo Frontend: http://localhost:5173
echo Backend:  http://localhost:8080
echo ==========================================
