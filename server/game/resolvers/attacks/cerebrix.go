package attacks

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Basic Attack
// Cost : <cost>
// Text : Deal <delta> Damage to a Minicon
func PsionicLance(cost int, delta int) dto.Resolver {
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
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Deals <delta> Damage to <count> Minicons for Each Card in Hand
func HierophantSpell(cost int, delta int) dto.Resolver {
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
				actions.AttackMinicon(ctx.Source, target,
					delta*len(ctx.Caster.Hand)))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}
