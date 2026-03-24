package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func RumblingSky(cost int, delta int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(delta), []dto.ClientTargetDTO{target}
	}
}

func StormageBeckoning(cost int, count int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		score := float64(0)
		if player.GetBoardSize() < int(player.MaxMiniconSlots) {
			score = float64(count) * AtkScore["Minicon"]
		}
		return score, []dto.ClientTargetDTO{}
	}
}

func CommandStormlets(cost int, delta int, stormletDamage int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		stormlets := float64(0)
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			if card.ID == uint(core.Stormlet) {
				stormlets++
			}
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(delta) + float64(stormletDamage)*stormlets, []dto.ClientTargetDTO{target, target}
	}
}

func CycloneFury(cost int, delta int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()

		stormlets := float64(0)
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			if card.ID == uint(core.Stormlet) {
				stormlets++
			}
		}
		return float64(delta) * stormlets * float64(state.GetDefPlayer().GetBoardSize()), []dto.ClientTargetDTO{}
	}
}