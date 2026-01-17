@echo off
REM DevShare Backend Installation Script for Windows

echo DevShare Backend Setup
echo =======================
echo.

REM Check Go
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Go is not installed. Please install Go 1.22+ from https://golang.org/dl/
    exit /b 1
)
echo Go installed

REM Install dependencies
echo.
echo Installing Go dependencies...
go mod download
echo Dependencies installed

REM Setup environment
echo.
echo Creating .env file...
if not exist .env (
    copy .env.example .env
    echo Please edit .env with your database credentials
)

REM Build backend
echo.
echo Building backend...
go build -o devshare-server.exe main.go
echo Backend built successfully

echo.
echo Setup complete!
echo.
echo To start the server:
echo   devshare-server.exe
echo.
echo Server will run on http://localhost:8080

pause
