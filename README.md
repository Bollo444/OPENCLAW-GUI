# OpenClaw GUI

Native Go GUI for OpenClaw - runs as single binary, embeds responsive web UI.

## Quick Start

1. Run configuration:
   - Linux: `./scripts/configure.sh`
   - Windows: `scripts\configure.bat`
   - Or manually edit `config.json`

2. Start server: `./openclaw-gui-linux` (or .exe on Windows)
3. Open browser: http://localhost:8080

## Features
- 10 channel adapters: Telegram, WhatsApp, LinkedIn, Twitter/X, Email, SMS, WeChat, Feishu, Slack, Discord
- Real-time WebSocket updates
- Embedded HTTP server with static UI
- Cross-platform: Linux, Windows, macOS
- tiny binary (~9MB)

## Configuration
- `config.json` - main configuration file
- Environment variables override config (for Docker/cloud)
- Run `./scripts/configure.sh` for interactive setup

See PROJECT_SUMMARY.md for architecture details.
