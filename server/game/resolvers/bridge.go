package resolvers

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Bridge Resolvers are Resolvers which need Registries in their Logic

// Text : Discard <support> Support Card from your Hand, Trigger it at the start of your next <turn> turns.
func TimeSplit(support int, turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}
		targets, err := dto.FilterTargets(ctx, core.CastHand)
		if err != nil {
			return err
		}

		supportTargets := []*dto.CardDTO{}
		for _, target := range targets {
			if target.Type == core.SupportCard {
				supportTargets = append(supportTargets, target)
			}
		}
		cardActions := []dto.Resolver{ actions.DiscardCards(ctx.Caster, supportTargets, support) }
		
		for _, target := range supportTargets {
			resolver := CardRegistry[target.ID]
			for i := 0; i < turns; i++ {
			cardActions = append(cardActions, actions.AddJob(resolver, uint(i) + 1))
			}
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}