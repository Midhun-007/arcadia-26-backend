package attacks

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
)

// Basic Attack
// Cost : <cost>
// Text : Applies <effect> to one enemy Minicon for <turns> Turns.
// Choose a friendly Minicon and it gains <charge> Charge.
func DisruptingPulse(cost int, effect core.Effect, turns int, charge int) dto.Resolver {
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
				actions.AddEffect(target, begin.Effects[effect], turns))
		}

		casterCount := 1
		casterTargets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Caster, casterTargets, &casterCount, nil)
		if err != nil {
			return err
		}
		for i := 0; i < casterCount; i++ {
			target := &casterTargets[i].Minicon
			attackActions = append(attackActions,
				actions.ModifyCharge(target, charge),
			)
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Choose two friendly Minicons. Swap the Charges between them, 
// If the latter is Psychic type, it gains <charge> Charge.
func ThoughtTransfer(cost int, charge int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 2

		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Caster, targets, &count, nil)
		if err != nil {
			return err
		}

		if (count < 2) {
			return errors.New("insufficient targets missing")
		}

		miniconA := targets[0].Minicon
		miniconB := targets[1].Minicon	

		attackActions := []dto.Resolver{
			func(ctx *dto.EventDTO) error { 
				miniconA.Charge, miniconB.Charge = miniconB.Charge, miniconA.Charge
				return nil
			},
		}
		if (miniconB.Element.Name == core.Psychic) {
			attackActions = append(attackActions, 
				actions.ModifyCharge(&miniconB, charge),
			)
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}