@echo off
REM SpecOps v2 - Version Validation Script (Windows Wrapper)
REM This script runs the bash version validator on Windows

where bash >nul 2>nul
if %errorlevel% neq 0 (
    echo Error: bash not found. Please install Git Bash or WSL.
    exit /b 1
)

bash "%~dp0validate-versions.sh" %*
