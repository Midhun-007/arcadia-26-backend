# Game Architecture & Design Principles

## Overview

The Arcadia backend implements a **layered game engine architecture** that separates data representation, game logic, and HTTP handling. This document describes the core architectural patterns and subsystems that power the turn-based card game mechanics.

---

## Directory Structure & Dependency Hierarchy

```
server/
├── core/                      # Constants and enums
├── model/                     # GORM database models
├── dto/                       # Data transfer objects
├── game/                      # Game engine
│   ├── actions/               # Atomic actions
|   |── hooks/                 # Game Hooks
│   ├── resolvers/             # Card mechanics
│   ├── begin/                 # Game initialization
│   └── registry.go            # Event registry
├── helper/                    # Business logic
│   ├── dungeon/
│   ├── minicon/
│   ├── player/
│   ├── user/
│   └── websocket/
├── middleware/                # HTTP middleware
├── controller/                # Request handlers
│   ├── admin/
│   ├── general/
│   ├── user/
│   └── deck/
└── router/                    # Route registration
```

---

## Layered Architecture

The codebase enforces a strict **four-layer dependency hierarchy**:

### Layer 1: Core & Data (Foundation Layer)

These packages form the dependency foundation and contain no business logic:

- **`server/core`**: Game constants and enums
- **`server/model`**: GORM database models (imports `core` only)
- **`server/dto`**: Data transfer objects and conversion functions (imports `model`, `core`)

### Layer 2: Game Engine (Mechanics Layer)

This layer implements the turn-based card game mechanics through composition:

#### `server/game/actions` - Atomic Gameplay Actions
Reusable, single-purpose functions that perform specific game operations. Each action is self-contained and composable.

**Pattern**: `func(ctx *EventDTO) error`
- Takes: EventDTO (Caster, Targets, Card, Board state)
- Returns: Error on validation failure
- Side Effects: Modifies minicon/player state directly

#### `server/game/resolvers` - Card Effects & Combat Logic
Complex card mechanics implemented as compositions of atomic actions. Mechanics functions build EventDTO context, then call actions in sequence.

#### `server/game/registry.go` - Event Registry
Maps database card strings to in-memory game logic. Enables runtime registration and dispatch of card mechanics.

### Layer 3: Service & Integration Layer

- **`server/helper`**: Bridges raw data and game engine
- **`server/middleware`**: HTTP interceptors for auth, logging, and rate limiting

### Layer 4: HTTP Handler Layer

- **`server/controller`**: HTTP request entry points that parse JSON, call game logic, and return responses

---

## Key Design Patterns

### 1. Atomic Actions & Composition

Instead of writing unique functions for every card effect, the engine uses **Atomic Actions**:

- Small, single-purpose functions (typically 5-20 lines)
- Handle validation, state mutation, and error cases
- Completely reusable across different card effects
- Examples: `DealDamage`, `GainShield`, `DrawCards`, `ApplyStatus`

**Benefits**:
- New cards are built by composing existing actions
- Consistent behavior across card types
- Easy to test and debug individual effects
- Reduces code duplication

### 2. Transient Event Context

The **EventDTO** acts as a transient context object:

```go
type EventDTO struct {
    Caster    *OwnedMinicon
    Targets   []*OwnedMinicon
    Card      *CardDTO
    Board     *BoardState
    // ... other contextual data
}
```

**Lifecycle**:
1. Created when user plays a card
2. Populated with source, target, and board state pointers
3. Passed through action chain for execution
4. Discarded after event completes

**Benefits**:
- Ensures data freshness (no stale pointers)
- Avoids passing many parameters between functions
- Single source of truth for event state
- Prevents bugs from conflicting state mutations

### 3. Type Safety Through DTOs

All game communication uses **Data Transfer Objects** instead of raw models:

- API responses contain DTOs
- Internal game state mutations use models
- Conversion functions (`ToMiniconDTO`, `ToCardDTO`) create snapshots
- Prevents accidental client-side mutation of server state

### 4. Registry Pattern for Mechanic Dispatch

Card effects are registered at startup:

```go
// In registry.go or mechanics files
func RegisterMechanics() {
    game.Registry["card_name"] = CardMechanicFunction
}

// During execution
if event, ok := game.Registry[cardName]; ok {
    err := event(eventDTO)
}
```

**Benefits**:
- String-based lookup (database-friendly)
- Runtime mechanic registration
- Easy to add new cards without modifying dispatcher
- Clear separation of card definitions from execution logic

---

## Game State & Card System

### Card & Deck System

**Deck Construction** (`server/game/begin/start-deck.go`):
- Cards loaded from database
- Card definitions enriched with minicon data
- Shuffled according to draw order
- Stored as `CardDTO` with populated minicon pointers

**Card Play Flow**:
1. Player selects card from hand
2. Target selection occurs (opponent minicons or AoE)
3. Card mechanic executes via Registry lookup
4. Card removed from hand, state persisted
