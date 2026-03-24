package player

import (
	"sync"
)

type Player struct {
	UserId       uint
	ReadChannel  chan []byte
	WriteChannel chan []byte
}

type ActivePlayersManagerType struct {
	mu      sync.RWMutex
	Players map[uint]*Player
}

var ActivePlayersManager *ActivePlayersManagerType

func (m *ActivePlayersManagerType) AddPlayer(player *Player) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Players[player.UserId] = player
	//m.BroadcastActivePlayers()
}

func (m *ActivePlayersManagerType) RemovePlayer(userID uint) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Players, userID)
	//m.BroadcastActivePlayers()
}

func (m *ActivePlayersManagerType) GetPlayer(userID uint) (*Player, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	player, exists := m.Players[userID]
	return player, exists
}

func (m *ActivePlayersManagerType) GetAllPlayers() []*Player {
	m.mu.RLock()
	defer m.mu.RUnlock()
	players := make([]*Player, 0, len(m.Players))
	for _, player := range m.Players {
		players = append(players, player)
	}
	return players
}

func NewActivePlayersManager() {
	ActivePlayersManager = &ActivePlayersManagerType{
		Players: make(map[uint]*Player),
	}
}
