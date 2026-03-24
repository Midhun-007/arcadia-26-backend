package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func ThoughtSpark(cost int, cards int, delta int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if len(player.Hand) < int(player.MaxHandSize) {
			return float64(delta) + AtkScore["Draw"], []dto.ClientTargetDTO{target}
		}
		return float64(delta), []dto.ClientTargetDTO{target}
	}
}

func CognitiveSurge(cost int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		cardAvl := int(player.MaxHandSize) - len(player.Hand)
		return AtkScore["Draw"] * float64(cardAvl), []dto.ClientTargetDTO{}
	}
}