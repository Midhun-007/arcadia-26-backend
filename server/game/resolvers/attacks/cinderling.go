package attacks

import (
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Basic Attack
// Cost : <cost>
// Text : Deals <delta> Damage on a Minicon and Removes all Shield
func Singe(cost int, delta int) dto.Resolver {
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
			shield := (*target).Shield
			attackActions = append(attackActions,
				actions.ModifyShield(target, -int(shield)),
				actions.AttackMinicon(ctx.Source, target, delta))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Deals <delta> Damage on a Minicon and Gives <charge> Charge to a random friendly minicon
func EmberFlare(cost int, delta int, charge int) dto.Resolver {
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

		cTargets := []*dto.MiniconDTO{}
		for _, card := range ctx.Caster.Board {
			if card != nil && card != ctx.Source {
				cTargets = append(cTargets, card.Minicon)
			}
		}

		attackActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, delta))
		}
		if len(cTargets) != 0 {
			RandomSlot := uint(rand.Intn(len(cTargets)))
			cTarget := &cTargets[RandomSlot]
			attackActions = append(attackActions, actions.ModifyCharge(cTarget, charge))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}