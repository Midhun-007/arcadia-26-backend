package begin

import (
	"github.com/delta/arcadia-backend-v2/server/dto"
	"gorm.io/gorm"
)

// Create Initial Game State
func CreateGameState(tx *gorm.DB, player1ID uint, player2ID uint) (dto.GameStateDTO, error) {
	player1, err := CreatePlayer(tx, player1ID, false)
	if err != nil {
		return dto.GameStateDTO{}, err
	}
	player2, err := CreatePlayer(tx, player2ID, true)
	if err != nil {
		return dto.GameStateDTO{}, err
	}

	hookManager := dto.HookManager{}

	return dto.GameStateDTO{
		Turn:        0,
		Player1:     player1,
		Player2:     player2,
		HookManager: &hookManager,
	}, nil
}
