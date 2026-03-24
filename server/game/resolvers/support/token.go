package support

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
)

// Text : Create <count> Tokens
func CreateTokens(name core.Minicon, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		card := begin.Tokens[name].Clone()
		cardActions := []dto.Resolver{actions.CreateMinicon(ctx.Caster, card, count)}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
