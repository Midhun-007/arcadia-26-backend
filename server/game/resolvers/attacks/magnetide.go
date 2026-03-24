package attacks

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Basic Attack
// Cost : <cost>
// Text : Restore <delta> Health and Draw <card> card
func MagneticDraw(cost int, delta int, card int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		attackActions := []dto.Resolver{
			actions.ModifyHealth(&ctx.Source.Minicon, delta),
			actions.DrawCards(ctx.Caster, card, true),
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Deals <delta> Damage, Give a Friendly Minicon <shield> Shield and <charge> Charge. If that is a Geo Minicon, it gains <extra> Charge
func MagneticFlow(cost int, delta int, shield int, charge int, extra int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 1

		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		targets, err := dto.FilterTargets(ctx, core.DefBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Caster, targets, &count, nil)
		if err != nil {
			return err
		}

		attackActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, delta))
		}
		
		CastCount := 1
		CastTargets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}

		for i := 0; i < min(len(CastTargets), CastCount); i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.ModifyShield(target, shield),
				actions.ModifyCharge(target, charge),
				func(ctx *dto.EventDTO) error {
					if (*target).Element.Name == core.Geo {
						return actions.ModifyCharge(target, extra)(ctx)
					}
					return nil
				},
			)
		}

		return actions.ExecuteActions(ctx, attackActions)
	}
}
