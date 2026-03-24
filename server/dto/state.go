package dto

type GameOverDTO struct {
	WinnerID    uint            `json:"winnerID"`
	IsOver      bool            `json:"isOver"`
	Trophies    uint            `json:"trophies"`
	WinnerCoins uint            `json:"winnerCoins"`
	LoserCoins  uint            `json:"loserCoins"`
	Rewards     []CardRewardDTO `json:"rewards"`
}

// GameState DTO
type GameStateDTO struct {
	GlobalEventID uint         `json:"globalEventID"`
	Player1       *PlayerDTO   `json:"player1,omitempty"`
	Player2       *PlayerDTO   `json:"player2,omitempty"`
	Turn          uint         `json:"turn"`
	HookManager   *HookManager `json:"hookManager,omitempty"`
	GameOver      GameOverDTO  `json:"gameOver"`
	IsDungeon     bool         `json:"isDungeon"`
}

// FrontEnd GameState DTO
type FrontGameStateDTO struct {
	GlobalEventID uint            `json:"globalEventID"`
	Player1       *FrontPlayerDTO `json:"player1"`
	Player2       *FrontPlayerDTO `json:"player2"`
	Turn          uint            `json:"turn"`
	GameOver      GameOverDTO     `json:"gameOver"`
	IsDungeon     bool            `json:"isDungeon"`
}

func (state *GameStateDTO) Clone() *GameStateDTO {
	if state == nil {
		return nil
	}

	return &GameStateDTO{
		Turn:        state.Turn,
		Player1:     state.Player1.Clone(),
		Player2:     state.Player2.Clone(),
		GameOver:    state.GameOver,
		HookManager: state.HookManager.Clone(),
		IsDungeon:   state.IsDungeon,
	}
}

// GameState Methods
func (state *GameStateDTO) ToFrontEnd() *FrontGameStateDTO {
	if state == nil {
		return nil
	}

	return &FrontGameStateDTO{
		GlobalEventID: state.GlobalEventID,
		Turn:          state.Turn,
		Player1:       state.Player1.CloneFront(),
		Player2:       state.Player2.CloneFront(),
		GameOver:      state.GameOver,
		IsDungeon:     state.IsDungeon,
	}
}

// State Methods
func (state *GameStateDTO) GetPlayerString() string {
	player := "Player2"
	if state.Turn%2 == 0 {
		player = "Player1"
	}
	return player
}

func (state *GameStateDTO) GetCurrPlayer() *PlayerDTO {
	player := state.Player2
	if state.Turn%2 == 0 {
		player = state.Player1
	}
	return player
}

func (state *GameStateDTO) GetDefPlayer() *PlayerDTO {
	player := state.Player1
	if state.Turn%2 == 0 {
		player = state.Player2
	}
	return player
}
