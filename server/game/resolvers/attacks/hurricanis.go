package attacks

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Basic Attack
// Cost : <cost>
// Text : Deals <delta> Damage on a Minicon and Gains <gain> Charge
func WindUpPunch(cost int, delta int, gain int) dto.Resolver {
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
		attackActions = append(attackActions, actions.ModifyCharge(&ctx.Source.Minicon, gain))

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
// Text : Consumes all Charges on Attack. Base Damage <delta> and <extra> Damage per Extra Charge.
func TempestBreaker(cost int, delta int, extra int) func(ctx *dto.EventDTO) error {
	return func(ctx *dto.EventDTO) error {
		count := 1
		sourceCharge := ctx.Source.Minicon.Charge

		targets, err := dto.FilterTargets(ctx, core.DefBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Defender, targets, &count, nil)
		if err != nil {
			return err
		}

		attackActions := []dto.Resolver{
			actions.HasSufficientCharge(&ctx.Source.Minicon, cost),
			actions.ModifyCharge(&ctx.Source.Minicon, -int(sourceCharge)),
		}
		sourceDamage := delta + (int(sourceCharge)-cost)*extra
		for i := 0; i < count; i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, sourceDamage))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}
