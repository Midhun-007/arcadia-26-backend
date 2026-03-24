package score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func ElementalHeal(element core.ElementName, amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil || card.Minicon.Element.Name != element {
				continue
			}

			if card.Minicon.Health <= card.Minicon.MaxHealth-uint(amount) {
				targets = append(targets, dto.ClientTargetDTO{
					ID:   card.EntityID,
					Type: core.CastBoard,
				})
			}
			
			if len(targets) == count {
				break
			}
		}

		if len(targets) > 0 {
			return core.MustPlay, targets
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func ElementalShield(element core.ElementName, amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil || card.Minicon.Element.Name != element {
				continue
			}

			targets = append(targets, dto.ClientTargetDTO{
				ID:   card.EntityID,
				Type: core.CastBoard,
			})
			
			if len(targets) == count {
				break
			}
		}

		if len(targets) > 0 {
			return core.MustPlay, targets
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func ElementalCharge(element core.ElementName, amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil || card.Minicon.Element.Name != element {
				continue
			}
			
			targets = append(targets, dto.ClientTargetDTO{
				ID:   card.EntityID,
				Type: core.CastBoard,
			})
			
			if len(targets) == count {
				break
			}
		}

		if len(targets) > 0 {
			return core.MustPlay, targets
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func ElementalDraw(element core.ElementName, count int, amount int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		hand := state.GetCurrPlayer().Hand
		cnt := 0

		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if card.Minicon.Element.Name == element {
				cnt++
			}
		}
		if cnt >= count && len(hand)+amount <= int(state.GetCurrPlayer().MaxHandSize) {
			return core.MustPlay, []dto.ClientTargetDTO{}
		}
		if cnt >= count && len(hand) < int(state.GetCurrPlayer().MaxHandSize) {
			return Score["ElementalDraw"], []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func CreateTokens(token core.Minicon, amount int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		available := int(player.MaxMiniconSlots) - player.GetBoardSize()
		if available > 0 {
			return core.MustPlay * (float64(min(amount, available)) / float64(amount)), []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func ElementalResonance(amount int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		elementCount := make(map[core.ElementName]int)
		
		for _, card := range board {
			if card != nil && card.Minicon != nil {
				elementCount[card.Minicon.Element.Name]++
			}
		}
		
		for _, count := range elementCount {
			if count >= 2 {
				return core.MustPlay, []dto.ClientTargetDTO{}
			}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}
