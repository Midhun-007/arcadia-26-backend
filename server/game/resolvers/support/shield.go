package support

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Give <delta> Shield on <count> Minicon
func GenericShield(delta int, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}
		err = actions.CountMinicons(ctx.Caster, targets, &count, nil)
		if err != nil {
			return err
		}

		cardActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := targets[i].Minicon
			cardActions = append(cardActions, actions.ModifyShield(&target, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Give <delta> Shield on <count> <Element> Minicon
func ElementalShield(element core.ElementName,
	delta int, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}
		err = actions.CountMinicons(ctx.Caster, targets, &count, nil)
		if err != nil {
			return err
		}

		cardActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := targets[i].Minicon
			cardActions = append(cardActions, actions.ValidateElement(&target, element))
			cardActions = append(cardActions, actions.ModifyShield(&target, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Choose an <element>, All friendly Minicons of that <element> gain <delta> Shield.
func ElementalResonance(delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("elemental resonance : missing caster")
		}
		if ctx.Element == nil {
			return errors.New("elemental resonance : missing selected element")
		}

		cardActions := []dto.Resolver{}

		for _, card := range ctx.Caster.Board {
			if card == nil {
				continue
			}

			target := card.Minicon
			if target.Element.Name == *ctx.Element {
				cardActions = append(cardActions, actions.ModifyShield(&target, delta))
			}
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
