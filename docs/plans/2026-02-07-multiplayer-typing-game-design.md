# Multiplayer Typing Game Design

**Date:** 2026-02-07  
**Status:** Draft

## Overview

Extend Typing Hero menjadi multiplayer racing game dengan arsitektur serverless. Room master bertindak sebagai game server, Firebase hanya untuk signaling/discovery.

## Requirements

- Serverless game (no dedicated game server)
- Player create room, others discover and join via room code
- Room master = game server (authoritative)
- Results stored locally di setiap player
- Platform agnostic
- Multiplayer via internet (NAT traversal via signaling)

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         ARCHITECTURE                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   ┌──────────┐         ┌─────────────────┐        ┌──────────┐  │
│   │ Player A │◄───────►│ Firebase RTDB   │◄──────►│ Player B │  │
│   │ (Master) │         │ (Signaling Only)│        │ (Guest)  │  │
│   └────┬─────┘         └─────────────────┘        └────┬─────┘  │
│        │                                                │        │
│        │              Direct TCP Connection             │        │
│        └────────────────────────────────────────────────┘        │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

**Flow:**
1. Room Master create room → generate 6-char code → publish ke Firebase (code + public IP)
2. Guest input room code → fetch IP dari Firebase → connect langsung ke Master via TCP
3. Firebase hanya untuk discovery (ephemeral data, auto-expire 1 hour)
4. Game traffic direct peer-to-peer, Master sebagai authoritative server

## Project Structure

```
racertui/
├── cmd/
│   └── racertui/
│       └── main.go           # Entry point
├── internal/
│   ├── game/
│   │   ├── engine.go         # Core game logic (shared single/multi)
│   │   ├── words.go          # Word list & generation
│   │   └── stats.go          # WPM, accuracy calculation
│   ├── network/
│   │   ├── server.go         # TCP server (room master)
│   │   ├── client.go         # TCP client (guest)
│   │   ├── protocol.go       # Message types & encoding
│   │   └── messages.go       # Message definitions
│   ├── signaling/
│   │   ├── firebase.go       # Firebase RTDB client
│   │   └── room.go           # Room code generation & management
│   ├── storage/
│   │   ├── history.go        # Local JSON storage
│   │   └── models.go         # GameResult, PlayerResult
│   └── tui/
│       ├── app.go            # Bubble Tea main app
│       ├── menu.go           # Main menu view
│       ├── lobby.go          # Room lobby view
│       ├── game.go           # Game view (racing)
│       └── results.go        # Results view
├── docs/
│   └── plans/
└── go.mod
```

## Network Protocol

### Message Types (JSON over TCP)

**Room Master → Guests:**
| Message | Description |
|---------|-------------|
| `PlayerJoined` | Player bergabung, broadcast ke semua |
| `PlayerLeft` | Player disconnect |
| `GameStart` | Countdown selesai, mulai race dengan text |
| `GameState` | Periodic update: semua player progress |
| `GameEnd` | Ada yang menang, final results |

**Guest → Room Master:**
| Message | Description |
|---------|-------------|
| `JoinRoom` | Request join dengan player name |
| `PlayerProgress` | Update typing progress (position, accuracy) |
| `PlayerFinished` | Player selesai mengetik |

### Message Flow

```
Guest                          Master                         Other Guests
  │                              │                                │
  │──── JoinRoom{name} ─────────►│                                │
  │                              │──── PlayerJoined{name} ───────►│
  │◄─── PlayerJoined{all} ───────│                                │
  │                              │                                │
  │◄─── GameStart{text,3s} ──────│──── GameStart{text,3s} ───────►│
  │                              │                                │
  │──── PlayerProgress ─────────►│                                │
  │                              │──── GameState{all} ───────────►│
  │◄─── GameState{all} ──────────│                                │
  │                              │                                │
  │──── PlayerFinished ─────────►│                                │
  │◄─── GameEnd{results} ────────│──── GameEnd{results} ─────────►│
```

### Protocol Details

- **Transport:** TCP with JSON messages
- **Framing:** Length-prefixed (4 bytes big-endian + JSON payload)
- **Heartbeat:** Every 5 seconds to detect disconnect
- **Timeouts:** 
  - Room expires after 1 hour idle
  - Player disconnect after 30s no heartbeat

## Data Models

### Room (Firebase - ephemeral)

```go
type Room struct {
    Code       string `json:"code"`        // "ABC123"
    MasterIP   string `json:"master_ip"`   // public IP + port
    MasterName string `json:"master_name"` // room creator name
    RoomName   string `json:"room_name"`   // "Benny's Room"
    Players    int    `json:"players"`     // current count
    MaxPlayers int    `json:"max_players"` // 8
    CreatedAt  int64  `json:"created_at"`  // unix timestamp
}
```

### Local Storage (`~/.racertui/history.json`)

```go
type GameResult struct {
    ID           string         `json:"id"`            // uuid
    Mode         string         `json:"mode"`          // "singleplayer" | "multiplayer"
    RoomCode     string         `json:"room_code"`     // multiplayer only
    PlayedAt     time.Time      `json:"played_at"`
    Duration     float64        `json:"duration_sec"`
    WPM          float64        `json:"wpm"`
    Accuracy     float64        `json:"accuracy"`
    Position     int            `json:"position"`      // 1st, 2nd, etc (multiplayer)
    TotalPlayers int            `json:"total_players"`
    Players      []PlayerResult `json:"players"`       // all player results
}

type PlayerResult struct {
    Name     string  `json:"name"`
    WPM      float64 `json:"wpm"`
    Accuracy float64 `json:"accuracy"`
    Position int     `json:"position"`
    Finished bool    `json:"finished"`
}
```

### Storage Behavior

- Append new results ke JSON array
- Keep last 100 games (auto-prune oldest)
- File created on first save
- Location: `~/.racertui/history.json`

## UI/UX Flow

### Screens

```
┌─────────────────┐
│   Main Menu     │
│                 │
│ > Single Player │
│   Multiplayer   │
│   History       │
│   Quit          │
└────────┬────────┘
         │
    ┌────┴────┐
    ▼         ▼
┌────────┐  ┌────────────┐
│ Single │  │ Multiplayer│
│ Player │  │   Menu     │
│ Game   │  │            │
└────────┘  │ > Create   │
            │   Join     │
            │   Back     │
            └─────┬──────┘
                  │
         ┌───────┴───────┐
         ▼               ▼
    ┌─────────┐    ┌──────────┐
    │ Create  │    │  Join    │
    │ Lobby   │    │  Screen  │
    │         │    │          │
    │ Code:   │    │ Enter    │
    │ ABC123  │    │ Code: _  │
    │         │    └────┬─────┘
    │ Players:│         │
    │ - You   │         ▼
    │ - ...   │◄────────┘
    │         │
    │ [Start] │
    └────┬────┘
         │
         ▼
    ┌─────────┐
    │  Race   │
    │  Game   │
    │         │
    │ Progress│
    │ bars    │
    └────┬────┘
         │
         ▼
    ┌─────────┐
    │ Results │
    │         │
    │ 1. You  │
    │ 2. Bob  │
    │ 3. ...  │
    └─────────┘
```

### Game Screen (Race Mode)

```
╔══════════════════════════════════════════════════════════════╗
║                    TYPING HERO - RACE                        ║
║                      Room: ABC123                            ║
╠══════════════════════════════════════════════════════════════╣
║                                                              ║
║  the quick brown fox jumps over the lazy dog                 ║
║  ▲                                                           ║
║                                                              ║
╠══════════════════════════════════════════════════════════════╣
║  Players:                                                    ║
║  ████████████████░░░░░░░░  You (78 WPM)          80%        ║
║  ██████████████░░░░░░░░░░  Alice (72 WPM)        70%        ║
║  ████████░░░░░░░░░░░░░░░░  Bob (65 WPM)          40%        ║
║  ██████░░░░░░░░░░░░░░░░░░  Charlie (60 WPM)      30%        ║
╚══════════════════════════════════════════════════════════════╝
```

## Game Settings

| Setting | Default | Range |
|---------|---------|-------|
| Word Count | 20 | 10-50 |
| Max Players | 8 | 2-8 |
| Countdown | 3 seconds | 3-10 |
| Room Timeout | 1 hour | - |

## Technical Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| TUI Framework | Bubble Tea | Popular, well-documented, good for games |
| Signaling | Firebase RTDB | Free tier, real-time, no server code needed |
| Transport | TCP | Reliable, ordered delivery for game state |
| Storage | Local JSON | Simple, no dependencies |
| Room Code | 6 alphanumeric | Easy to share, 2B+ combinations |

## Dependencies

```go
require (
    github.com/charmbracelet/bubbletea  // TUI framework
    github.com/charmbracelet/lipgloss   // Styling
    github.com/charmbracelet/bubbles    // Common components
    firebase.google.com/go/v4           // Firebase SDK
    github.com/google/uuid              // UUID generation
)
```

## Implementation Phases

### Phase 1: Refactor & Foundation
- [ ] Restructure project to new layout
- [ ] Extract game logic to `internal/game/`
- [ ] Setup Bubble Tea app skeleton
- [ ] Implement main menu

### Phase 2: Single Player Migration
- [ ] Port existing game to Bubble Tea
- [ ] Add local storage for results
- [ ] Add history view

### Phase 3: Networking
- [ ] Implement TCP server (room master)
- [ ] Implement TCP client (guest)
- [ ] Define message protocol
- [ ] Add Firebase signaling

### Phase 4: Multiplayer Game
- [ ] Create/join room flow
- [ ] Lobby with player list
- [ ] Synchronized game start
- [ ] Real-time progress sync
- [ ] Results & storage

### Phase 5: Polish
- [ ] Error handling & reconnection
- [ ] UI polish & animations
- [ ] Testing across platforms
- [ ] Documentation

## Open Questions

1. **NAT Traversal:** Direct TCP won't work if master is behind strict NAT. Options:
   - Document that master needs port forwarding
   - Add TURN relay as fallback (requires server)
   - Use WebRTC for NAT traversal

2. **Cheating:** Master is authoritative but could cheat. Accept for now (casual game).

3. **Disconnect handling:** If master disconnects mid-game, game ends for all. Could add master migration later.
