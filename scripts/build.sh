#!/usr/bin/env bash
# Compila os binários do host atual para plugins/claude-ping/bin (desenvolvimento local).
set -e
cd "$(dirname "$0")/.."
V="${1:-dev}"
B=plugins/claude-ping/bin
case "$OSTYPE" in
  msys*|cygwin*|win32*)
    go build -trimpath -ldflags "-s -w -X main.version=$V" -o $B/claude-ping-windows.exe ./cmd/claude-ping
    go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$V" -o $B/claude-ping-windows-gui.exe ./cmd/claude-ping ;;
  darwin*) go build -trimpath -ldflags "-s -w -X main.version=$V" -o $B/claude-ping-darwin ./cmd/claude-ping ;;
  *) go build -trimpath -ldflags "-s -w -X main.version=$V" -o "$B/claude-ping-linux-$(uname -m)" ./cmd/claude-ping ;;
esac
