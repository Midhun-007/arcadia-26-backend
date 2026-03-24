package attack_score

import (
	"math"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func StoneBind(cost int, delta int, effect core.Effect, turns int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(delta) + float64(turns)*AtkScore["Effect"], []dto.ClientTargetDTO{target}
	}
}

func GeodeShatter(cost int, delta int, effect core.Effect, turns int, extend int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		defender := state.GetDefPlayer()

		minHealth := math.Inf(1)
		effects := float64(0)
		for _, card := range defender.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			minicon := card.Minicon
			if float64(minicon.Health) < minHealth {
				target.ID = card.EntityID
				effects = float64(len(card.Minicon.Effects))
			}
		}

		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(delta) + (float64(turns+extend)+effects)*AtkScore["Effect"], []dto.ClientTargetDTO{target}
	}
}

func RunesOfJudgement(cost int, effect core.Effect, turns int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.CastBoard,
		}

		player := state.GetCurrPlayer()
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			minicon := card.Minicon
			if minicon.HasPassive() {
				target.ID = card.EntityID
			}
		}

		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(turns) * AtkScore["Effect"], []dto.ClientTargetDTO{target}
	}
}