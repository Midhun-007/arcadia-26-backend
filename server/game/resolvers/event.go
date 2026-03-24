package resolvers

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Create Event Context
func CreateEvent(state *dto.GameStateDTO, sourceID uint,
	targets []dto.ClientTargetDTO, element *core.ElementName) (*dto.EventDTO, error) {

	var caster *dto.PlayerDTO
	var defender *dto.PlayerDTO

	if state.Player1 == nil || state.Player2 == nil {
		return nil, errors.New("missing player to create context")
	}

	// Get Caster and Defender
	if state.Turn%2 == 0 {
		// Players
		caster = state.Player1
		defender = state.Player2
	} else {
		// Players
		caster = state.Player2
		defender = state.Player1
	}
	
	var source *dto.CardDTO

	// Get Source Minicon
	if sourceID != 0 {
		for _, card := range caster.Hand {
			if card != nil && card.EntityID == sourceID && card.Type == core.StrategyCard {
				if caster.Metadata.IsStrategy {
					return nil, errors.New("can only play atmost 1 strategy card per turn")
				} 
				caster.Metadata.IsStrategy = true
				break
			}
		}
		for _, card := range caster.Board {
			if card != nil && card.EntityID == sourceID {
				source = card
				break
			}
		}
	}

	// Get Target Cards
	cardTargets := []*dto.TargetDTO{}
	for _, target := range targets {
		cards := []*dto.CardDTO{}
		switch target.Type {
			// Caster Cases
			case core.CastBoard:
				cards = caster.Board
			case core.CastHand:
				cards = caster.Hand
			case core.CastDiscard:
				cards = caster.Discard
			case core.CastDeck:
				cards = caster.Deck

			// Defender Cases
			case core.DefBoard:
				cards = defender.Board
			case core.DefDiscard:
				cards = defender.Discard

			default:
				// Fallback or error handling
				return nil, errors.New("invalid target type")
		}

		for _, card := range cards {
			if card != nil && card.EntityID == target.ID {
				cardTargets = append(cardTargets, &dto.TargetDTO{
					Card: card,
					Type: target.Type,
				})
			}
		}
	}

	return &dto.EventDTO{
		State:				state,
		Caster:   		caster,
		Defender: 		defender,

		Source:  			source,
		Targets: 			cardTargets,

		HookManager: 	state.HookManager,
		Element:			element,
	}, nil
}
