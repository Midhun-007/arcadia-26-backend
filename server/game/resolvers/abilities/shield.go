package abilities

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Give another random Minicon <shield> Shield. If it is a <element> Minicon, it also gains <charge> Charge.
func GetShieldElemCharge(element core.ElementName,
	shield int, charge int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		targets := []*dto.MiniconDTO{}
		for _, card := range ctx.Caster.Board {
			if card != nil && card.Minicon != source.Minicon {
				targets = append(targets, card.Minicon)
			}
		}

		if len(targets) == 0 {
			return nil
		}

		RandomSlot := uint(rand.Intn(len(targets)))
		target := targets[RandomSlot]

		abilityActions := []dto.Resolver{
			actions.ModifyShield(&target, 1),
		}
		if target.Element.Name == element {
			abilityActions = append(abilityActions,
				actions.ModifyCharge(&target, 1))
		}
		return actions.ExecuteActions(ctx, abilityActions)
	}
}

// Text : Give Friendly Minicons below <health> Health <shield> Shield.
func ConditionalGetShield(health uint, shield int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		abilityActions := []dto.Resolver{}
		for _, card := range ctx.Caster.Board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if card.Minicon.Health < health {
				abilityActions = append(abilityActions, 
					actions.ModifyShield(&card.Minicon, 1))
			}
		}

		return actions.ExecuteActions(ctx, abilityActions)
	}
}
