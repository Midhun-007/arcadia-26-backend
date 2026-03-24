package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func EmberScratch(cost int, delta int, bonus int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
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
				if card.Minicon.Element.Name == core.Flame {
					score = float64(bonus)
				}
				break
			}
		}

		return score, []dto.ClientTargetDTO{target}
	}
}

func BlazingTrail(cost int, delta int, extra int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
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

		if source != nil && source.Minicon != nil {
			if float64(source.Minicon.Health) < float64(source.Minicon.MaxHealth)/2 {
				score += float64(extra)
			}
		}

		return score, []dto.ClientTargetDTO{target}
	}
}
