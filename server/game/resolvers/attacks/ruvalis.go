package attacks

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
)

// Basic Attack
// Cost : <cost>
// Text : Deals <delta> Damage and applies the <effect> Effect for <turns> Turns
func StoneBind(cost int, delta int, effect core.Effect, turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 1

		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		targets, err := dto.FilterTargets(ctx, core.DefBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Defender, targets, &count, nil)
		if err != nil {
			return err
		}

		attackActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, &target, delta))
			attackActions = append(attackActions,
				actions.AddEffect(&target, begin.Effects[effect], turns))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Deals <delta> Damage, Applies the <effect> Effect for <turn> Turns,
// if the Enemy Minicon already has effects, extend each of those effects by <extend> Turns.
func GeodeShatter(cost int, delta int,
	effect core.Effect, turns int, extend int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 1

		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		targets, err := dto.FilterTargets(ctx, core.DefBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Defender, targets, &count, nil)
		if err != nil {
			return err
		}

		attackActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, delta))
			attackActions = append(attackActions,
				actions.ExtendAllEffects(target, extend))
			attackActions = append(attackActions,
				actions.AddEffect(target, begin.Effects[effect], turns))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Elite Attack
// Cost : <cost>
// Text : Applies the <effect> Effect for <turns> Turns
func RunesOfJudgement(cost int, effect core.Effect, turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 1

		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Caster, targets, &count, nil)
		if err != nil {
			return err
		}

		attackActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := targets[i].Minicon
			attackActions = append(attackActions,
				actions.AddEffect(&target, begin.Effects[effect], turns),
			)
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}
