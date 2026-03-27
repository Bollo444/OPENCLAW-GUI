#!/bin/bash
set -e

BIN_NAME="openclaw-gui"

if ! command -v go &> /dev/null; then
    echo "Go is not installed. Please install Go 1.21+"
    exit 1
fi

echo "Downloading dependencies..."
go mod download

echo "Building for Linux..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "${BIN_NAME}-linux" ./cmd/server

echo "Building for Windows..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "${BIN_NAME}-windows.exe" ./cmd/server

echo "✅ Build complete: ${BIN_NAME}-linux, ${BIN_NAME}-windows.exe"
