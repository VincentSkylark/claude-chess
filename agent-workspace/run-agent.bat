@echo off
REM run-agent.bat - Wrapper for run_agent.py
REM
REM This batch file provides a simple interface to the Python orchestration script.
REM
REM Usage: run-agent.bat [status|next|auto|loop] [--max N]

setlocal

REM Get the script directory
set "SCRIPT_DIR=%~dp0"
set "PYTHON_SCRIPT=%SCRIPT_DIR%run_agent.py"

REM Check if Python script exists
if not exist "%PYTHON_SCRIPT%" (
    echo [ERROR] run_agent.py not found at: %PYTHON_SCRIPT%
    exit /b 1
)

REM Check for Python
where python >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Python not found. Please install Python 3.x
    exit /b 1
)

REM Run the Python script with all arguments
python "%PYTHON_SCRIPT%" %*

exit /b %ERRORLEVEL%
