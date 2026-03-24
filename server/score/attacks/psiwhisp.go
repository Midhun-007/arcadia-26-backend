package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func DisruptingPulse(cost int, effect core.Effect, turns int, charge int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		defTarget := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}
		castTarget := dto.ClientTargetDTO{
			ID:   0,
			Type: core.CastBoard,
		}

		maxCharge := 0
		player := state.GetCurrPlayer()
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			minicon := card.Minicon
			if minicon.Charge > uint(maxCharge) {
				castTarget.ID = card.EntityID
			}
		}

		defTarget.ID = GetAtkTarget(state)
		if defTarget.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(charge)*AtkScore["Charge"] + float64(turns)*AtkScore["Effect"], []dto.ClientTargetDTO{castTarget, defTarget}
	}
}

func ThoughtTransfer(cost int, charge int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		if player.GetBoardSize() < 2 {
			return 0, []dto.ClientTargetDTO{}
		}

		score := float64(10)
		for _, card := range player.Board {
			if card != nil && card.Minicon != nil && card.Minicon.Element.Name == core.Psychic {
				score += float64(charge) * AtkScore["Charge"]
				break
			}
		}
		return score, []dto.ClientTargetDTO{}
	}
}
