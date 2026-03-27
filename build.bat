@echo off
set BIN_NAME=openclaw-gui

echo Downloading dependencies...
go mod download
if errorlevel 1 (
    echo Go not found or mod download failed
    pause
    exit /b 1
)

echo Building for Windows...
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -o "%BIN_NAME%-windows.exe" .\cmd\server

echo Building for Linux...
set GOOS=linux
go build -o "%BIN_NAME%-linux" .\cmd\server

echo Build complete: %BIN_NAME%-windows.exe, %BIN_NAME%-linux
pause
