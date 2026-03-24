package bot

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/score"
)

func FindBestAttack(state *dto.GameStateDTO) *dto.ClientActionDTO {
	player := state.GetCurrPlayer()
	maxScore := float64(0)
	var bestAction *dto.ClientActionDTO

	for _, card := range player.Board {
		if card == nil || card.Minicon == nil {
			continue
		}

		minicon := card.Minicon
		for _, ability := range minicon.Abilities {
			if minicon.Charge >= ability.Cost {
				atkScore, targets := score.GetAtkScore(state, card, ability.ID)
				if atkScore > maxScore {
					maxScore = atkScore
					bestAction = &dto.ClientActionDTO{
						Type:        core.UseAttack,
						ResolverID:  ability.ID,
						EntityID:    card.EntityID,
						TargetSlots: targets,
					}
				}
			}
		}
	}
	return bestAction
}

func GenerateBotAction(state *dto.GameStateDTO) dto.ClientActionDTO {
	player := state.GetCurrPlayer()
	hand := player.Hand

	if player.GetBoardSize() < int(player.MaxMiniconSlots) {
		for _, card := range hand {
			if card != nil && card.Type == core.MiniconCard {
				return dto.ClientActionDTO{
					Type:        core.PlayCard,
					ResolverID:  card.ID,
					EntityID:    card.EntityID,
					TargetSlots: []dto.ClientTargetDTO{},
				}
			}
		}
	}

	if len(hand) > 0 && player.Metadata.Events < core.MaxBotEvents {
		maxCardScore := float64(0)
		action := dto.ClientActionDTO{EntityID: 0}
		for _, card := range hand {
			if card == nil || (card.Type == core.StrategyCard && player.Metadata.IsStrategy) {
				continue
			}
			cardScore, targets := score.GetCardScore(state, card.ID, false)
			if cardScore > maxCardScore && (player.Metadata.Events == 0 || cardScore > core.MinBotScore) {
				maxCardScore = cardScore
				action = dto.ClientActionDTO{
					Type:        core.PlayCard,
					ResolverID:  card.ID,
					EntityID:    card.EntityID,
					TargetSlots: targets,
				}
			}
		}
		if maxCardScore > 0 {
			return action
		}
	}

	if player.Metadata.Attacks > 0 {
		if action := FindBestAttack(state); action != nil {
			return *action
		}
	}
	return dto.ClientActionDTO{Type: core.EndTurn}
}
