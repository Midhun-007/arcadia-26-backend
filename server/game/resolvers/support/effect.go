package support

import (
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
)

// Text : Apply the <effect> Effect to <count> Enemy Minicon for <turn> Turns.
func GiveEffect(effect core.Effect, count int, turns int) dto.Resolver {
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
			cardActions = append(cardActions,
				actions.AddEffect(&target, begin.Effects[effect], turns))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Remove <amount> Random Effect from <count> Minicon
func RemoveRandomEffect(amount int, count int) dto.Resolver {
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
			if len(target.Effects) == 0 {
				continue
			}

			RandomEffect := uint(rand.Intn(len(target.Effects)))
			cardActions = append(cardActions,
				actions.RemoveEffect(&target, target.Effects[RandomEffect]))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Remove all effects from <count> Minicon
func RemoveAllEffects(count int) dto.Resolver {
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
			cardActions = append(cardActions, actions.RemoveAllEffect(&target))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
