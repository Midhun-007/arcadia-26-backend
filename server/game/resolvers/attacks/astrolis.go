package attacks

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Basic Attack
// Cost : <cost>
// Text : Draw <cards> Cards and Deal <delta> Damage to a random enemy minicon
func ThoughtSpark(cost int, cards int, delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		count := 1

		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)
		if ctx.Defender.Board == nil {
			return errors.New("thought spark : missing defender")
		}

		attackActions := []dto.Resolver{actions.DrawCards(ctx.Caster, cards, true)}

		availableTargets := []*dto.MiniconDTO{}
		for _, card := range ctx.Defender.Board {
			if card != nil {
				availableTargets = append(availableTargets, card.Minicon)
			}
		}
		count = min(count, len(availableTargets))

		rand.Shuffle(len(availableTargets), func(i, j int) {
			availableTargets[i], availableTargets[j] = availableTargets[j], availableTargets[i]
		})

		for i := 0; i < count; i++ {
			attackActions = append(attackActions,
				actions.AttackMinicon(ctx.Source, &availableTargets[i], delta))
		}
		return actions.ExecuteActions(ctx, attackActions)
	}
}

// Advanced Attack
// Cost : <cost>
// Text : Draw Cards until your hand is full
func CognitiveSurge(cost int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		actions.AttackActions(ctx, ctx.Caster, ctx.Source, cost)

		available := int(ctx.Caster.MaxHandSize) - len(ctx.Caster.Hand)
		attackActions := []dto.Resolver{}
		attackActions = append(attackActions,
			actions.DrawCards(ctx.Caster, available, true),
		)
		return actions.ExecuteActions(ctx, attackActions)
	}
}
