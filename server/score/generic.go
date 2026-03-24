package score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func HealMinicon(amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		
		var targets []dto.ClientTargetDTO
		
		// Simple logic: pick 'count' minicons with the lowest health that need healing
		// For now, just finding minicons that can take the full heal amount
		for _, card := range board {
			if card == nil || card.Minicon == nil {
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
			if len(targets) == count {
				return core.MustPlay, targets
			}
			return Score["TwinMend"] * float64(len(targets)), targets
		}

		return 0, []dto.ClientTargetDTO{}
	}
}

func ShieldMinicon(amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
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

func ChargeMinicon(amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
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

func DrawCards(amount int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		hand := state.GetCurrPlayer().Hand
		if len(hand)+amount <= int(state.GetCurrPlayer().MaxHandSize) {
			return core.MustPlay, []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func RemoveAllEffects(count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		maxEffects := 0
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if len(card.Minicon.Effects) > 0 {
				targets = append(targets, dto.ClientTargetDTO{
					ID:   card.EntityID,
					Type: core.CastBoard,
				})
				if len(card.Minicon.Effects) > maxEffects {
					maxEffects = len(card.Minicon.Effects)
				}
			}
			if len(targets) == count {
				break
			}
		}

		if len(targets) > 0 {
			return float64(maxEffects) * Score["BlessingGods"], targets
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func GiveEffect(effect core.Effect, duration int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetDefPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			targets = append(targets, dto.ClientTargetDTO{
				ID:   card.EntityID,
				Type: core.DefBoard,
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

func RemoveCharge(amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetDefPlayer().Board
		var targets []dto.ClientTargetDTO
		maxCharge := -1
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if int(card.Minicon.Charge) > maxCharge || maxCharge == -1 {
				maxCharge = int(card.Minicon.Charge)
			}
			if card.Minicon.Charge > 0 {
				targets = append(targets, dto.ClientTargetDTO{
					ID:   card.EntityID,
					Type: core.DefBoard,
				})
			}
			if len(targets) == count {
				break
			}
		}
		return float64(max(0, maxCharge)) * Score["EssenceBreaker"], targets
	}
}

func RemoveRandomEffect(count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		maxEffects := 0
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if len(card.Minicon.Effects) > 0 {
				targets = append(targets, dto.ClientTargetDTO{
					ID:   card.EntityID,
					Type: core.CastBoard,
				})
				if len(card.Minicon.Effects) > maxEffects {
					maxEffects = len(card.Minicon.Effects)
				}
			}
			if len(targets) == count {
				break
			}
		}
		return float64(maxEffects) * Score["GentleDispel"], targets
	}
}

func ConditionalHeal(threshold int, amount int, count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if int(card.Minicon.Health) < threshold {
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

func QuickRetreat(count int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		board := player.Board
		var targets []dto.ClientTargetDTO
		
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if card.Minicon.Health < 20 {
				targets = append(targets, dto.ClientTargetDTO{
					ID:   card.EntityID,
					Type: core.CastBoard,
				})
			}
			if len(targets) == count {
				break
			}
		}
		if len(targets) > 0 && len(player.Hand)+len(targets) <= int(player.MaxHandSize) {
			return core.MustPlay, targets
		}
		return 0, []dto.ClientTargetDTO{}
	}
}
