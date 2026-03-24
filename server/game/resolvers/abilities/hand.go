package abilities

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : If you have a full hand, increase hand size by <count>.
func IncreaseHandSize(count uint) dto.PassiveResolver {
	return func(ctx *dto.EventDTO, source *dto.CardDTO) error {
		if ctx.Caster == nil {
			return errors.New("increase hand size : missing caster")
		}

		cardActions := []dto.Resolver{
			func(ctx *dto.EventDTO) error {
				if len(ctx.Caster.Hand) == int(ctx.Caster.MaxHandSize) {
					ctx.Caster.MaxHandSize += count
				}
				return nil
			},
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
