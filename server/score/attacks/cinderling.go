package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func Singe(cost int, delta int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}

		score := float64(delta)

		defender := state.GetDefPlayer()
		for _, card := range defender.Board {
			if card != nil && card.EntityID == target.ID && card.Minicon != nil {
				if card.Minicon.Shield > 0 {
					score += 5 * float64(card.Minicon.Shield)
				}
				break
			}
		}

		return score, []dto.ClientTargetDTO{target}
	}
}

func EmberFlare(cost int, delta int, charge int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}

		score := float64(delta)

		count := state.GetCurrPlayer().GetBoardSize()
		if count > 1 {
			score += float64(charge) * AtkScore["Charge"]
		}

		return score, []dto.ClientTargetDTO{target}
	}
}