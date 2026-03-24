package support

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Get <delta> Charge on <count> Minicon
func GenericCharge(delta int, count int) dto.Resolver {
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
			cardActions = append(cardActions, actions.ModifyCharge(&target, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Get <delta> Charge on <count> <Element> Minicon
func ElementalCharge(element core.ElementName,
	delta int, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}
		err = actions.CountMinicons(ctx.Caster, targets, &count, &element)
		if err != nil {
			return err
		}

		cardActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := targets[i].Minicon
			cardActions = append(cardActions, actions.ValidateElement(&target, element),
				actions.ModifyCharge(&target, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Remove <delta> Charge on <count> Minicon
func RemoveCharge(delta int, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {

		targets, err := dto.FilterTargets(ctx, core.DefBoard)
		if err != nil {
			return err
		}
		err = actions.CountMinicons(ctx.Defender, targets, &count, nil)
		if err != nil {
			return err
		}

		cardActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := targets[i].Minicon
			cardActions = append(cardActions, actions.ModifyCharge(&target, -delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
