package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func RubbleAid(cost int, health int, count int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		if source == nil || source.Minicon == nil {
			return 0, []dto.ClientTargetDTO{}
		}
		player := state.GetCurrPlayer()
		rubbles := 0
		for _, card := range player.Board {
			if card == nil {
				continue
			}

			if card.ID == uint(core.Rubblette) ||
				card.ID == uint(core.RubblePaw) {
				rubbles++
			}
		}
		maxHeal := float64(health * rubbles)

		missingHealth := float64(0)
		if source.Minicon.MaxHealth > source.Minicon.Health {
			missingHealth = float64(source.Minicon.MaxHealth - source.Minicon.Health)
		}

		actualHeal := missingHealth
		if maxHeal < actualHeal {
			actualHeal = maxHeal
		}

		healScore := AtkScore["Heal"] * actualHeal

		createScore := float64(0)
		if player.GetBoardSize() < int(player.MaxMiniconSlots) {
			createScore = float64(count) * AtkScore["Minicon"]
		} else {
			createScore = 0
		}
		return healScore + createScore, []dto.ClientTargetDTO{}
	}
}

func RiseOfTheEarthborns(cost int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		rubbletteCount := 0
		for _, card := range player.Board {
			if card != nil && card.ID == uint(core.Rubblette) {
				rubbletteCount++
			}
		}

		if rubbletteCount > 0 {
			return float64(rubbletteCount) * 20, []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func StoneSwipe(cost int, delta int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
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

func CoreAwakening(cost int, health uint) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		if source == nil || source.Minicon == nil {
			return 0, []dto.ClientTargetDTO{}
		}

		if source.Minicon.Health < 15 {
			return core.MustPlay, []dto.ClientTargetDTO{}
		}
		return 40, []dto.ClientTargetDTO{}
	}
}