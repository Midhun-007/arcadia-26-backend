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
// Text : Deals <delta> Damage on a Minicon
func RumblingSky(cost int, delta int) dto.Resolver {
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

// Basic Attack
// Cost : <cost>
// Text : Summon <count> Stormlet
func StormageBeckoning(cost int, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		stormlet := begin.Tokens[core.Stormlet].Clone()

		attackActions := []dto.Resolver{}
		attackActions = append(attackActions,
			actions.CreateMinicon(ctx.Caster, stormlet, count),
		)

		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Deal <delta> Damage to a target. 
// Direct all your Stormlets to attack a single Minicon.
func CommandStormlets(cost int, delta int, stormletDamage int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 1
		strikes := 1

		stormCount := count + strikes
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		targets, err := dto.FilterTargets(ctx, core.DefBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Defender, targets, &stormCount, nil)
		if err != nil {
			return err
		}

		attackActions := []dto.Resolver{}
		for i := 0; i < min(count, stormCount); i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, delta))
		}

		stormlets := 0
		for _, card := range ctx.Caster.Board {
			if card != nil && card.ID == uint(core.Stormlet) {
				stormlets++
			}
		}

		burst := stormletDamage * stormlets
		for i := count; i < stormCount; i++ {
			target := &targets[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, burst))
		}

		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Consumes all Stormlets and deals <delta> Damage per Stormlet to all Minicons.
func CycloneFury(cost int, delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}
		if ctx.Defender == nil {
			return errors.New("missing defender")
		}

		stormlets := 0
		for _, card := range ctx.Caster.Board {
			if card != nil && card.ID == uint(core.Stormlet) {
				stormlets++
			}
		}

		attackActions := []dto.Resolver{}
		burstDamage := delta * stormlets
		for i := 0; i < len(ctx.Defender.Board); i++ {
			if ctx.Defender.Board[i] == nil || ctx.Defender.Board[i].Minicon == nil {
				continue
			}
			target := &ctx.Defender.Board[i].Minicon
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, target, burstDamage))
		}

		return actions.ExecuteActions(ctx, attackActions)
	}
}
