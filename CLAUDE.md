# SyncBridge

## What is this?
A cross-device sync app that connects Android phones with Windows/Linux desktops over local WiFi. No cloud, no account, no data leaves the network.

## Tech Stack
- **Desktop app:** Go (single binary, cross-compiles to Windows + Linux)
- **Android app:** Kotlin (native, NOT React Native — we need NotificationListenerService)
- **Communication:** WebSocket over local WiFi (no cloud relay server)
- **Encryption:** AES-256-GCM
- **Payment:** LemonSqueezy (Merchant of Record, no GST needed)

## Architecture
```
Android App (Kotlin)
    ↕ WebSocket over local WiFi
Desktop App (Go) — runs as background process with system tray
    → Shows native desktop notifications
    → Syncs clipboard
    → Transfers files
```

The desktop app IS the server. It runs a WebSocket server on the local IP. The Android app connects to it as a client. No cloud relay, no Redis, no DynamoDB.

## Project Structure
```
syncbridge/
├── desktop/                    ← Go project (single codebase, both OS)
│   ├── main.go                 ← Entry point, message routing
│   ├── go.mod
│   ├── server/websocket.go     ← WebSocket server
│   ├── notification/
│   │   ├── notify_linux.go     ← notify-send / D-Bus
│   │   └── notify_windows.go   ← PowerShell toast notifications
│   ├── clipboard/
│   │   ├── clip_linux.go       ← xclip / wl-clipboard
│   │   └── clip_windows.go     ← PowerShell clipboard
│   ├── pairing/qr.go           ← QR code generation for phone scanning
│   ├── crypto/encrypt.go       ← AES-256-GCM
│   ├── tray/tray.go            ← System tray icon + menu
│   ├── models/message.go       ← Shared message types
│   └── cmd/test_client/main.go ← Fake phone simulator for testing
│
├── android/                    ← Android Studio project (Kotlin)
│   └── app/src/main/
│       ├── kotlin/
│       │   ├── NotificationService.kt   ← NotificationListenerService
│       │   ├── WebSocketClient.kt       ← Connects to desktop
│       │   ├── ClipboardSync.kt
│       │   ├── FileTransfer.kt
│       │   ├── QRScanner.kt
│       │   └── MainActivity.kt
│       └── AndroidManifest.xml
│
├── Makefile
├── README.md
└── CLAUDE.md                   ← This file
```

## Platform-Specific Code
Use Go build tags for OS differences:
```go
// notify_linux.go
//go:build linux

// notify_windows.go
//go:build windows
```

## WebSocket Protocol
All messages use this envelope:
```json
{
  "type": "notification",
  "payload": { ... },
  "timestamp": 1716000000000
}
```

### Message Types
| Type | Direction | Description |
|------|-----------|-------------|
| `notification` | Phone → Desktop | New notification from phone |
| `dismiss` | Desktop → Phone | Dismiss a notification |
| `reply` | Desktop → Phone | Reply to a notification |
| `clipboard` | Phone → Desktop | Clipboard content from phone |
| `clipboard_push` | Desktop → Phone | Push clipboard to phone |
| `battery` | Phone → Desktop | Battery level + charging status |
| `dnd_status` | Phone → Desktop | Do Not Disturb on/off |
| `file_offer` | Phone ↔ Desktop | Propose file transfer |
| `file_accept` | Phone ↔ Desktop | Accept file transfer |
| `file_chunk` | Phone ↔ Desktop | File data chunk |
| `file_complete` | Phone ↔ Desktop | Transfer complete |
| `media_info` | Phone → Desktop | Current playing track |
| `ring_phone` | Desktop → Phone | Ring phone at max volume |
| `ping` / `pong` | Both | Keep-alive |
| `pair_ack` | Desktop → Phone | Pairing confirmed |

## Feature Roadmap

### MVP (Current phase — Week 1-3)
- [x] Go WebSocket server
- [x] Message models/types
- [x] Linux notification display (notify-send)
- [x] Windows notification display (PowerShell toast)
- [x] QR code pairing
- [x] AES-256-GCM encryption module
- [x] Clipboard read/write (Linux + Windows)
- [x] Test client (fake phone simulator)
- [ ] System tray icon (getlantern/systray)
- [ ] Android NotificationListenerService
- [ ] Android WebSocket client
- [ ] Android QR scanner
- [ ] Android foreground service (stay alive)
- [ ] End-to-end testing phone → desktop

### V2 (Week 4-6)
- [ ] Clipboard sync both ways (live)
- [ ] Reply to notifications from desktop
- [ ] File transfer (HTTP on Go server)
- [ ] App filter (choose which apps to sync)
- [ ] Phone battery level on tray icon
- [ ] DND sync

### V3 (Month 2+) — Paid features
- [ ] Notification history + search
- [ ] Call alerts with caller name
- [ ] Recent photos from phone
- [ ] Media controls (play/pause/skip)
- [ ] Ring my phone
- [ ] Remote keyboard input
- [ ] LemonSqueezy license key validation

## Key Decisions
- **No cloud relay** — local WiFi only, zero server costs
- **No user accounts** — QR code pairing, device-to-device
- **No React Native** — need NotificationListenerService (native only)
- **No team features** — consumer product only
- **Go for desktop** — single binary, cross-compile, low resources (~10MB RAM)
- **Kotlin for Android** — official recommended, coroutines for async

## Build Commands
```bash
make windows    # → build/syncbridge.exe
make linux      # → build/syncbridge
make dev        # → build for current OS
make run        # → run locally
make test-client # → build fake phone simulator
make deps       # → go mod tidy + download
```

## Testing
Run desktop server in terminal 1:
```bash
make run
```
Run fake phone in terminal 2:
```bash
go run desktop/cmd/test_client/main.go --token TOKEN_FROM_SERVER
```
Modes: `--mode interactive` (default), `--mode burst`, `--mode stress`

## Go Dependencies
- `github.com/gorilla/websocket` — WebSocket server
- `github.com/skip2/go-qrcode` — QR code generation
- `github.com/getlantern/systray` — system tray icon
- No Redis, no DynamoDB, no cloud dependencies

## Android Dependencies
- OkHttp — WebSocket client
- ML Kit or ZXing — QR code scanner
- Kotlin Coroutines — async
- AndroidX — lifecycle, foreground service

## Monetization
- Free: notifications, clipboard, file transfer, battery, DND, media controls, ring phone
- Paid ($15 one-time via LemonSqueezy): reply from laptop, notification history, call alerts, recent photos, remote keyboard
- No GST needed — LemonSqueezy is Merchant of Record

## Competitor Context
- Phone Link: Samsung-only for full features
- KDE Connect: Local-only, Linux-first, no business model
- Intel Unison: DISCONTINUED June 2025 — this is our opportunity
- Pushbullet: Abandoned
- AirDroid: Outdated UX
- LocalSend: File transfer only, no notifications

## Style Guidelines
- Keep Go code idiomatic — short variable names, error handling with if err != nil
- Use build tags for platform code, never runtime OS checks
- Android: MVVM pattern, Kotlin coroutines, no RxJava
- All messages encrypted before sending over WebSocket
