package abilities

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : All Friendly Minicons restore <delta> Health
func FriendlyRestoreHealth(delta int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}
		if ctx.Defender == nil {
			return errors.New("missing defender")
		}

		player := ctx.Defender
		for _, card := range ctx.Caster.Board {
			if card == nil || card.Minicon == nil {
				continue
			}
			if card == source {
				player = ctx.Caster
				break
			}
		}

		cardActions := []dto.Resolver{}
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}
			cardActions = append(cardActions, 
					actions.ModifyHealth(&card.Minicon, delta))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Deal <delta> damage to <count> Random Minicons
func AttackRandomMinicon(delta int, count int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if ctx.Defender == nil || ctx.Defender.Board == nil {
			return errors.New("missing defender")
		}

		abilityActions := []dto.Resolver{}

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
			abilityActions = append(abilityActions,
				actions.AttackMinicon(source, &availableTargets[i], delta))
		}
		return actions.ExecuteActions(ctx, abilityActions)
	}
}

// Text : Deal <delta> damage and gains <charge> Charge
func SelfDamageGainCharge(delta int, charge int) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if source == nil || source.Minicon == nil {
			return errors.New("missing defender")
		}

		abilityActions := []dto.Resolver{
			actions.ModifyHealth(&source.Minicon, -delta),
			actions.ModifyCharge(&source.Minicon, 1),
		}
		return actions.ExecuteActions(ctx, abilityActions)
	}
}
