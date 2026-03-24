package dto

import (
	"errors"
	"sync"
	"time"

	"github.com/delta/arcadia-backend-v2/server/core"
)

type Match struct {
	MatchID string

	Player1ID uint
	Player2ID uint
	Player1Trophies uint
	Player2Trophies uint

	MatchType core.MatchType
	Game *GameStateDTO

	IO map[uint]MatchIO
	CreatedAt time.Time
	Mu sync.Mutex
	Started bool

	RuntimeReady chan struct{}
}

func (m *Match) AttachIO(playerID uint, io MatchIO) error {
    m.Mu.Lock()
    defer m.Mu.Unlock()

    if _, exists := m.IO[playerID]; exists {
        return errors.New("player already connected")
    }

    m.IO[playerID] = io
    return nil
}

func (m *Match) BothPlayersConnected() bool {
	return len(m.IO) == 2
}


type MatchIO struct {
	Input  <-chan []byte
	Output chan<- []byte
}

type MatchManager struct {
	Mu      sync.Mutex
	Matches map[string]*Match
}

func (mm *MatchManager) AddMatch(match *Match) {
	mm.Mu.Lock()
	defer mm.Mu.Unlock()
	mm.Matches[match.MatchID] = match
}

func (mm *MatchManager) GetMatch(matchID string) (*Match, bool) {
	mm.Mu.Lock()
	defer mm.Mu.Unlock()
	m, ok := mm.Matches[matchID]
	return m, ok
}

func (mm *MatchManager) RemoveMatch(matchID string) {
	mm.Mu.Lock()
	defer mm.Mu.Unlock()
	delete(mm.Matches, matchID)
}

func (mm *MatchManager) IsPlayerInMatch(playerID uint) bool {
	mm.Mu.Lock()
	defer mm.Mu.Unlock()

	for _, match := range mm.Matches {
		if match.Player1ID == playerID || match.Player2ID == playerID {
			return true
		}
	}
	return false
}

func (mm *MatchManager) GetMatchByPlayer(playerID uint) (*Match, bool) {
	mm.Mu.Lock()
	defer mm.Mu.Unlock()

	for _, match := range mm.Matches {
		if match.Player1ID == playerID || match.Player2ID == playerID {
			return match, true
		}
	}
	return nil, false
}