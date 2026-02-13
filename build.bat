@echo off
REM Build script for Chess Game Application (Windows)
REM Builds both frontend and backend for production

echo ==========================================
echo Building Chess Game Application
echo ==========================================

REM Get the script directory
cd /d "%~dp0"

REM Create dist directory
if not exist "dist" mkdir dist

REM Build Frontend
echo.
echo Building Frontend...
echo ------------------------------------------
cd frontend

REM Install dependencies if needed
if not exist "node_modules" (
    echo Installing frontend dependencies...
    call npm install
)

REM Build for production
echo Running Vite build...
call npm run build

REM Copy dist to root dist folder
if exist "..\dist\frontend" rmdir /s /q "..\dist\frontend"
xcopy /e /i /q "dist" "..\dist\frontend"

cd /d "%~dp0"
echo Frontend build complete!

REM Build Backend
echo.
echo Building Backend...
echo ------------------------------------------
cd backend

REM Set Go flags for production
set CGO_ENABLED=0

REM Build the binary
echo Compiling Go binary...
go build -ldflags="-s -w" -o "..\dist\chess-server.exe" .\cmd\server

cd /d "%~dp0"
echo Backend build complete!

REM Summary
echo.
echo ==========================================
echo Build Complete!
echo ==========================================
echo.
echo Output files:
echo   - dist\frontend\    (Frontend static files)
echo   - dist\chess-server.exe (Backend binary)
echo.
echo To run the application:
echo   1. Start backend: dist\chess-server.exe
echo   2. Serve frontend with any static file server
echo.
