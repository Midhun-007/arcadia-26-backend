package support

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Restore <delta> Health on <count> Minicon
func GenericHeal(delta int, count int) dto.Resolver {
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
			cardActions = append(cardActions, actions.ModifyHealth(&target, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Restore <delta> Health on <count> <Element> Minicon
func ElementalHeal(element core.ElementName,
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
			cardActions = append(cardActions, actions.ModifyHealth(&target, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : If <count> Minicon is below <condition> Health, Restore <delta> Health on it.
func ConditionalHeal(condition uint,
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
			if target.Health < condition {
				cardActions = append(cardActions, actions.ModifyHealth(&target, delta))
			}
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
