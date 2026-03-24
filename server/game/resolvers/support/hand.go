package support

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Draw <card> Cards
func GenericDraw(card int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		cardActions := []dto.Resolver{actions.DrawCards(ctx.Caster, card, true)}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : If you have <count> <element> Minicons, Draw <amount> cards
func ElementalDraw(element core.ElementName,
	count int, amount int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster.Board == nil {
			return errors.New("caster not found")
		}
		available := 0

		for _, card := range ctx.Caster.Board {
			if card != nil {
				if card.Minicon.Element.Name == element {
					available++
				}
			}
		}

		if available >= count {
			cardActions := []dto.Resolver{actions.DrawCards(ctx.Caster, amount, true)}
			return actions.ExecuteActions(ctx, cardActions)
		}
		return nil
	}
}

// Text : Return <count> Minicon back to your Hand
func QuickRetreat(count int) dto.Resolver {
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
			card := targets[i]
			cardActions = append(cardActions,
				actions.RetreatMinicon(ctx.Caster, card.EntityID))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
