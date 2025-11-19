@echo off
REM Build script for Performance Monitoring Service

echo ======================================
echo Performance Monitoring Service Builder
echo ======================================
echo.

REM Check if Go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    pause
    exit /b 1
)

echo Step 1: Downloading dependencies...
go mod download
if %errorlevel% neq 0 (
    echo ERROR: Failed to download dependencies
    pause
    exit /b 1
)
echo Dependencies downloaded successfully.
echo.

echo Step 2: Building application...
go build -o performance-monitor.exe
if %errorlevel% neq 0 (
    echo ERROR: Build failed
    pause
    exit /b 1
)
echo Build completed successfully.
echo.

echo Step 3: Checking for config file...
if not exist config.json (
    echo WARNING: config.json not found
    echo Creating config.json from example...
    if exist config.json.example (
        copy config.json.example config.json
        echo config.json created. Please edit it with your settings.
    ) else (
        echo ERROR: config.json.example not found
        pause
        exit /b 1
    )
) else (
    echo config.json found.
)
echo.

echo ======================================
echo Build completed successfully!
echo ======================================
echo.
echo Executable: performance-monitor.exe
echo.
echo To run in test mode (once): performance-monitor.exe -once
echo To run as service:          performance-monitor.exe
echo.
pause
