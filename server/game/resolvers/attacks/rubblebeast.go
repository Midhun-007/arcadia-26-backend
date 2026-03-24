package attacks

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
	"github.com/delta/arcadia-backend-v2/server/game/hooks"
)

// Passive Ability
// Hook : At Turn Start
// Text : If you control <limit> Rubblettes, Summon <count> Rubblettes.
func CrumbleBorn(limit int, count int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		available := 0
		rubbles := 0
		for _, card := range ctx.Caster.Board {
			if card == nil {
				available++
				continue
			}

			if card.ID == uint(core.Rubblette) ||
				card.ID == uint(core.RubblePaw) {
				rubbles++
			}
		}

		abilityActions := []dto.Resolver{}
		if rubbles <= limit {
			rubblette := begin.Tokens[core.Rubblette].Clone()
			abilityActions = append(abilityActions,
				actions.CreateMinicon(ctx.Caster, rubblette, min(available, count)),
			)
		}
		return actions.ExecuteActions(ctx, abilityActions)
	}
}

// Basic Attack
// Cost : <cost>
// Text : Heal <health> Health for each Rubblette and RubblePaw in play.
// Summon <count> Rubblette
func RubbleAid(cost int, health int, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)

		available := 0
		rubbles := 0
		for _, card := range ctx.Caster.Board {
			if card == nil {
				available++
				continue
			}

			if card.ID == uint(core.Rubblette) ||
				card.ID == uint(core.RubblePaw) {
				rubbles++
			}
		}

		rubblette := begin.Tokens[core.Rubblette].Clone()
		attackActions := []dto.Resolver{
			actions.ModifyHealth(&ctx.Source.Minicon, rubbles*health),
			actions.CreateMinicon(ctx.Caster, rubblette, min(available, count)),
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Evolves all Rubblettes into RubblePaws
func RiseOfTheEarthborns(cost int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)

		for _, card := range ctx.Caster.Board {
			if card != nil && card.ID == uint(core.Rubblette) {
				Evolve := begin.Tokens[core.RubblePaw].Clone()
				Evolve.EntityID = card.EntityID

				*card = Evolve

				hooks.UnSubscribe(ctx, card.EntityID)
				hooks.Subscribe(ctx, ctx.Caster.ID, card.EntityID, core.RubblePaw)
			}
		}
		return nil
	}
}

// Basic Attack
// Cost : <cost>
// Text : Deals <delta> Damage on a Minicon
func StoneSwipe(cost int, delta int) dto.Resolver {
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
// Text : Evolves into RubbleBeast with <health> Health
func CoreAwakening(cost int, health uint) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)

		Evolve := begin.Tokens[core.RubbleBeast].Clone()
		Evolve.EntityID = ctx.Source.EntityID

		*ctx.Source = Evolve
		ctx.Source.Minicon.Health = health

		hooks.UnSubscribe(ctx, ctx.Source.EntityID)
		hooks.Subscribe(ctx, ctx.Caster.ID, ctx.Source.EntityID, core.RubbleBeast)
		return nil
	}
}
