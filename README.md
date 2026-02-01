# Horizon Checker

Horizon Checker is a modern, high-performance user and connection monitoring tool, rewritten from scratch with a focus on stability, memory management, and a beautiful Glassmorphism UI.

## Features

- **Glassmorphism UI**: A modern, responsive interface with a blue theme.
- **Improved Caching**: Efficient in-memory caching with background garbage collection to prevent memory leaks and reduce system load.
- **Robust Architecture**: Built using Clean Architecture (Hexagonal) principles.
- **Connection Monitoring**: Accurate SSH and OpenVPN connection counting.
- **Device Management**: Simple device ID management using SQLite.

## Project Structure

```
HorizonChecker/
├── cmd/
│   └── horizon/       # Main application entry point
├── internal/
│   ├── core/          # Domain entities and interfaces
│   ├── service/       # Business logic
│   ├── platform/      # Implementations (Cache, DB, Sys)
│   └── handler/       # HTTP handlers and UI
└── go.mod             # Go module definition
```

## How to Build

You need Go 1.21 or higher installed.

```bash
cd HorizonChecker
go mod tidy
go build -o horizon cmd/horizon/main.go
```

## How to Run

```bash
./horizon --port 5000
```

## Installation (Systemd)

1. Build the binary and move it to `/usr/local/bin/horizon`.
2. Create a systemd service:

```ini
[Unit]
Description=Horizon Checker Service
After=network.target

[Service]
ExecStart=/usr/local/bin/horizon --port 5000
Restart=always
User=root

[Install]
WantedBy=multi-user.target
```

3. Enable and start:
```bash
systemctl enable horizon
systemctl start horizon
```
