# UPS Monitor

A desktop UPS monitoring application built with [Wails](https://wails.io/) (Go + Vue 3 + TypeScript). It communicates with UPS devices via the HID-MegaUSB protocol on Windows.

## About

This project monitors UPS status in real time, including input/output voltage, frequency, load, battery capacity, temperature, and running mode. It features:

- Auto-detection and connection to HID UPS devices on Windows
- Real-time SVG topology diagram with animated power flow
- Digital gauges and status indicators
- Alert history and event logging stored in SQLite

## Prerequisites

- [Go](https://go.dev/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2.12+
- For Windows cross-compilation on Linux: `mingw-w64` toolchain

## Live Development

To run in live development mode with hot reload:

```bash
wails dev
```

This starts the Vite dev server and the Wails backend. The frontend dev server is available at http://localhost:34115.

## Building

### Frontend only

```bash
cd frontend
npm run build
```

### Current platform

```bash
wails build
```

The output binary is placed in `build/bin/`.

### Cross-compile for Windows (from Linux)

This project uses CGO for the Windows HID driver, so you need a MinGW cross compiler:

```bash
# Debian / Ubuntu
sudo apt install mingw-w64

# Build Windows amd64 binary
CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc wails build -platform windows/amd64 -clean
```

The Windows executable is generated at:

```
build/bin/ups-monitor.exe
```

### Run tests

```bash
go test ./...
```

## Project Structure

- `api/` — Wails binding handlers
- `app.go` — Wails app entry and exposed methods
- `driver/hid/` — Windows HID UPS driver
- `frontend/` — Vue 3 + TypeScript frontend
- `protocol/` — MegaUSB / MEC0003 protocol parser
- `repository/` — SQLite data persistence
- `service/` — Background polling and alerting services

## Configuration

You can configure the project by editing `wails.json`. More information about project settings can be found at https://wails.io/docs/reference/project-config.
