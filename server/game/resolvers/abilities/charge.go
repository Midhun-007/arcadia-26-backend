package abilities

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : <name> gets <delta> Charge
func GainCharge(delta int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		cardActions := []dto.Resolver{ actions.ModifyCharge(&source.Minicon, delta) }
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Give <delta> Charge to another random friendly minicon
func GiveCharge(delta int) dto.PassiveResolver {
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
			actions.ModifyCharge(&target, delta),
		}
		return actions.ExecuteActions(ctx, abilityActions)
	}
}

