package attacks

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Basic Attack
// Cost : <cost>
// Text : Deals <delta> Damage. If the target is a Flame Minicon, deal <bonus> Damage instead.
func EmberScratch(cost int, delta int, bonus int) dto.Resolver {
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
			if (*target).Element.Name == core.Flame {
				attackActions = append(attackActions,
					actions.AttackMinicon(ctx.Source, target, delta))
			} else {
				attackActions = append(attackActions,
					actions.AttackMinicon(ctx.Source, target, bonus))
			}
			
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Deals <delta> Damage. If Pyronix has less than half of its health, deal <extra> Damage.
func BlazingTrail(cost int, delta int, extra int) dto.Resolver {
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
			damage := delta
			if float64(ctx.Source.Minicon.Health) < float64(ctx.Source.Minicon.MaxHealth)/2 {
				damage += extra
			}
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, damage))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}
