package attack_score

import (
	"math"

	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Support
var AtkScore = map[string]float64{
	"Heal": 1.5,
	"Draw":		15,
	"Effect": 10,
	"Charge": 12,
	"Shield": 12,
	"Minicon": 15,
}

func GetAtkTarget(state *dto.GameStateDTO) uint {
	defender := state.GetDefPlayer()

	cardID := uint(0)
	minHealth := math.Inf(1)
	for _, card := range defender.Board {
		if card == nil || card.Minicon == nil {
			continue
		}

		minicon := card.Minicon
		if float64(minicon.Health) < minHealth {
			cardID = card.EntityID
		}
	}
	return cardID
}