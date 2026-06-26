# Agent Guide — UPS Monitor

> This file is written for AI coding agents. It assumes no prior knowledge of the project. All information below is derived from the actual source files in this repository.

---

## 1. Project overview

**UPS Monitor** is a desktop UPS monitoring application built with [Wails v2](https://wails.io/) (Go backend + Vue 3 / TypeScript frontend). It communicates with UPS devices on Windows using the HID-MegaUSB / MEC0003 protocol and stores telemetry, alerts, and events in a local SQLite database.

Core capabilities:

- Auto-detection and connection to HID UPS devices on Windows.
- Real-time SVG topology diagram with animated power flow (AC input → rectifier → inverter → AC output / battery).
- Digital gauges and status indicators.
- Alert history and event logging stored in SQLite.
- System tray icon on Windows (show / quit).

The project is primarily authored in English; a small amount of Chinese UI copy exists in `frontend/src/views/HistoryPage.vue`.

---

## 2. Technology stack

| Layer | Technology | Notes |
|-------|------------|-------|
| Backend | Go 1.23+ (module `ups-monitor`) | `go.mod` declares `go 1.23.0`. |
| Desktop framework | Wails v2.12+ | Cross-platform Go + web frontend. |
| Frontend framework | Vue 3 + TypeScript | Vite-based build, single-file components. |
| Routing | vue-router 4 | Uses `createMemoryHistory` (no browser address bar). |
| Charts | Chart.js 4 | Used in the History page. |
| Database | SQLite 3 via `github.com/mattn/go-sqlite3` | WAL mode enabled. |
| Serial | `go.bug.st/serial` | Abstraction for future serial-based UPS support. |
| Notifications | `github.com/gen2brain/beeep` | Used for alert toasts on Windows. |
| System tray | `github.com/getlantern/systray` | Windows only; stub on other platforms. |
| HID / Windows API | `golang.org/x/sys/windows` | Direct syscalls to `setupapi.dll`, `hid.dll`, `kernel32.dll`. |

---

## 3. Project structure

```
.
├── api/                    # Wails binding handlers
│   └── handler.go          # App lifecycle, dashboard/history/alerts endpoints, auto-connect
├── app.go                  # Wails App struct and exposed method wrappers
├── build/                  # Wails build assets
│   ├── bin/                # Compiled binaries
│   ├── darwin/
│   ├── windows/            # icon.ico, manifest, installer templates, info.json
│   └── appicon.png
├── driver/hid/             # Windows HID UPS driver
│   ├── driver_windows.go   # setupapi/hid.dll implementation
│   ├── hidlog.go           # Optional debug logger
│   ├── stub_other.go       # Non-Windows stub returning an error
│   └── types.go            # Driver interface
├── frontend/               # Vue 3 + TypeScript frontend
│   ├── src/
│   │   ├── components/     # Vue UI components (TopologyView, DigitalGauges, etc.)
│   │   ├── composables/    # useUPSData polling composable
│   │   ├── router/         # vue-router memory-history routes
│   │   ├── types/          # TypeScript interfaces for UPS data
│   │   ├── views/          # MonitoringPage, HistoryPage, LogPage
│   │   ├── App.vue
│   │   └── main.ts
│   ├── wailsjs/            # Auto-generated Wails JS bindings (DO NOT EDIT)
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   └── vite.config.ts
├── main.go                 # Entry point: embeds frontend/dist, runs Wails + tray
├── protocol/               # MegaUSB / MEC0003 protocol parser
│   ├── parser.go           # ParseQ1, ParseMegaUSB, ParseF, ParseQF, ParseQV
│   ├── parser_test.go
│   ├── megatec.go          # Command builders (Q1, F, QF, QV)
│   └── ups_types.go        # UPSStatus and SBits structs
├── repository/             # SQLite persistence
│   ├── db.go               # Schema and DB open
│   ├── alerts.go           # Alert / event CRUD
│   ├── ups_data.go         # Snapshot insert / query with down-sampling
│   ├── maintenance.go      # VACUUM helper
│   └── ups_data_test.go
├── serial/                 # Serial port abstraction
│   └── port.go
├── service/                # Background services
│   ├── alerter.go          # Alert evaluation, transitions, Windows notifications
│   ├── hidpoller.go        # HID-specific polling loop
│   ├── maintenance.go      # Scheduled cleanup / vacuum
│   └── poller.go           # Generic serial-based polling loop (legacy / future use)
├── tray.go                 # Windows system tray implementation
├── tray_stub.go            # Non-Windows tray no-op
├── wails.json              # Wails project configuration
├── go.mod / go.sum
├── README.md               # Human-facing docs
└── preview.html            # Static UI mock-up / preview (not part of the build)
```

---

## 4. Runtime architecture

1. **Startup (`main.go`)**
   - Creates `App` (from `app.go`) with a hard-coded `version = "1.0.0"`.
   - Starts the platform-specific system tray.
   - Runs Wails with `OnStartup` / `OnShutdown` hooks and binds the `App` instance.

2. **App lifecycle (`app.go` / `api/handler.go`)**
   - `Startup` opens SQLite, records an `APP_START` event, calls `AutoConnect`, and starts a 10-second reconnect watchdog.
   - `Shutdown` records `APP_SHUTDOWN`, stops the poller, cancels context, and closes the DB.

3. **HID driver (`driver/hid/driver_windows.go`)**
   - Enumerates HID devices via `SetupDi*` APIs.
   - Recognizes UPS devices by usage page (`0x84` Power Device, `0x85` Battery System, `0x86` Uninterruptible) or by known VID/PID `0001:0000` (MEC0003).
   - Reads status through three strategies: `HidD_GetFeature`, `HidD_GetInputReport`, overlapped `ReadFile`.
   - For MEC0003 / MegaUSB devices, reads a status string from USB string descriptor index 3 and parses it with `protocol.ParseMegaUSB`.
   - On non-Windows platforms `OpenUPS()` returns an error.

4. **Polling (`service/hidpoller.go`)**
   - Polls every 3 seconds.
   - Resolves stale active alerts on start.
   - Inserts snapshots into SQLite.
   - Calls `Alerter.Evaluate` for state transitions and notifications.

5. **Alerts (`service/alerter.go`)**
   - Persistent alerts: `COMM_LOST`, `ON_BATTERY`, `LOW_BATTERY`, `UPS_FAULT`, `LOW_CAPACITY`, `CRITICAL_CAPACITY`.
   - One-time transition events: utility fail/restore, bypass on/off, self-test, AVR active/inactive, etc.
   - Uses `beeep.Notify` for Windows toast notifications.

6. **Maintenance (`service/maintenance.go` / `repository/maintenance.go`)**
   - Runs 30 seconds after startup, then every 24 hours.
   - Deletes snapshots and events older than 7 days, then `VACUUM`s the DB.

7. **Frontend**
   - `useUPSData.ts` polls `GetDashboard` every 3 seconds via the generated Wails binding.
   - Three routes: `/` Monitoring, `/history` History chart, `/log` paginated alert/event log.

---

## 5. Database

- **Engine:** SQLite 3 with WAL mode (`?_journal_mode=WAL`).
- **Path:** platform-specific config directory:
  - Windows: `%APPDATA%/ups-monitor/ups_monitor.db`
  - Linux: `~/.config/ups-monitor/ups_monitor.db`
  - macOS: `~/Library/Application Support/ups-monitor/ups_monitor.db`
- **Tables:**
  - `ups_snapshots` — polled telemetry.
  - `alert_events` — alerts and one-time events (`resolved` flag for persistent alerts).
- **Retention:** 7 days for both snapshots and events; automatic cleanup in `service/maintenance.go`.

---

## 6. Build and test commands

### Prerequisites

- Go 1.21+ (repo declares 1.23.0; CI/dev environment uses 1.24.x).
- Node.js 18+.
- Wails CLI v2.12+ (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).
- For Windows cross-compilation on Linux: `mingw-w64`.

### Live development

```bash
wails dev
```

Starts the Vite dev server and the Wails backend. The frontend dev server is available at `http://localhost:34115` by default.

### Build current platform

```bash
wails build
```

Output binary is placed in `build/bin/`.

### Build frontend only

```bash
cd frontend
npm install
npm run build
```

`npm run build` runs `vue-tsc --noEmit && vite build`.

### Cross-compile for Windows from Linux

This project uses CGO for the Windows HID driver, so a MinGW cross compiler is required:

```bash
# Debian / Ubuntu
sudo apt install mingw-w64

# Build Windows amd64 binary
CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc wails build -platform windows/amd64 -clean
```

Output: `build/bin/ups-monitor.exe`.

### Run tests

```bash
go test ./...
```

Current test coverage:

- `protocol/parser_test.go` — Q1, MegaUSB, SBits, F, QF, QV parsing.
- `repository/ups_data_test.go` — snapshot insert + retrieval with a temporary SQLite DB.

There are no tests for `api`, `driver/hid`, `serial`, or `service`.

---

## 7. Code style guidelines

### Go

- Standard Go formatting (`gofmt`).
- Package layout by responsibility: `api`, `protocol`, `repository`, `service`, `driver/hid`, `serial`.
- Errors are logged with `log.Printf` rather than returned to the frontend in most cases.
- Build tags are used for platform-specific files:
  - `//go:build windows` — `driver/hid/driver_windows.go`, `tray.go`.
  - `//go:build !windows` — `driver/hid/stub_other.go`, `tray_stub.go`.
- Unsafe pointers and direct Windows syscalls are confined to `driver/hid/driver_windows.go`.

### Frontend

- Vue 3 Composition API with `<script setup lang="ts">`.
- Components are single-file `.vue` files with scoped styles.
- The project uses inline SVG for the topology diagram.
- Type definitions are in `frontend/src/types/ups.ts` and should be kept in sync with `protocol/ups_types.go`.
- Wails JS bindings in `frontend/wailsjs/` are auto-generated. **Do not edit them by hand.** Regenerate with `wails dev` or `wails generate module`.

---

## 8. Testing instructions

1. Run the Go unit tests:

   ```bash
   go test ./...
   ```

2. To add new parser tests, extend `protocol/parser_test.go`.
3. To add repository tests, use a temporary DB file (see `repository/ups_data_test.go` for the pattern).
4. Manual / integration testing requires a Windows machine with a compatible HID UPS device. The Linux build cannot exercise the HID driver because `driver/hid/stub_other.go` returns an error.

---

## 9. Security considerations

- **Unsafe code:** `driver/hid/driver_windows.go` uses `unsafe.Pointer` and direct `syscall` calls to Windows DLLs. Changes here require careful review of struct sizes, calling conventions, and handle lifecycles.
- **Database:** SQLite files are created in the user config directory with `0755` directory permissions. The DB contains local telemetry only; no network transmission occurs.
- **CGO:** Windows builds require CGO because the HID driver calls the MinGW C toolchain. Linux/macOS builds do not use CGO for this project.
- **Notifications:** `beeep.Notify` is used for local desktop alerts. No remote notification service is involved.
- **Embedded assets:** `main.go` embeds `frontend/dist`. Do not commit secrets or sensitive files into `frontend/dist`.

---

## 10. Important conventions and caveats

- **Version:** The application version is a constant in `main.go` (`const version = "1.0.0"`). Bump it when releasing.
- **Generated bindings:** `frontend/wailsjs/go/main/App.d.ts` and `frontend/wailsjs/go/models.ts` are generated from Go structs/methods. If you change `api/handler.go` or `app.go` signatures, regenerate the bindings.
- **Polling intervals:** Backend HID poll is 3 seconds; frontend dashboard poll is 3 seconds; history chart auto-refresh is 5 seconds; reconnect watchdog is 10 seconds; maintenance is daily.
- **Alert de-duplication:** `repository.InsertAlert` skips creating a new row if an unresolved alert with the same `code` already exists. Use `repository.InsertEvent` for non-deduplicated one-time events.
- **Capacity estimation:** For MegaUSB devices that do not report capacity, the driver estimates it from the battery voltage assuming a 12 V lead-acid battery (90 % → 0 %, 110 % → 100 %).
- **Cross-platform expectation:** The app compiles on Linux/macOS but the HID driver is non-functional there. The system tray is also a no-op on non-Windows platforms.
