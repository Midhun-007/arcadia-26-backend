package strategy

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
)

// Text : Sacrifice <sacrifice> Minicons and Fill your Board with <name> Minicons.
func SacrificeFillBoard(sacrifice int, name core.Minicon) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Caster, targets, &sacrifice, nil)
		if err != nil {
			return err
		}
		if sacrifice == 0 {
			return errors.New("no minicon to sacrifice")
		}

		cardActions := []dto.Resolver{}
		for i := 0; i < sacrifice; i++ {
			target := &targets[i].Minicon
			cardActions = append(cardActions, actions.ModifyHealth(target, -int((*target).Health)))
		}

		available := sacrifice
		for _, card := range ctx.Caster.Board {
			if card == nil {
				available++
			}
		}

		rubblette := begin.Tokens[name].Clone()
		cardActions = append(cardActions, actions.CreateMinicon(ctx.Caster, rubblette, available))
		return actions.ExecuteActions(ctx, cardActions)
	}
}