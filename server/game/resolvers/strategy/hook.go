package strategy

import (
	"errors"
	"math"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Text : For <hookType>, <resolver> for <turns>.
func StratHooks(hookType core.HookType, 
	resolver dto.PassiveResolver, turns uint) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.HookManager == nil {
			return errors.New("missing hook manager")
		}
		(*ctx.HookManager)[hookType] = append((*ctx.HookManager)[hookType], 
			&dto.HookDTO{
				Type: hookType,
				Resolver: resolver,
				TriggerPerTurn: uint(math.Inf(1)),
				Turns: turns,
			})
		return nil
	}
}