package hooks

import (
	"math"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

var HookMappings = map[core.Minicon][]dto.HookDTO{}

func Register(name core.Minicon, hookType core.HookType, 
	resolver dto.PassiveResolver, triggerPerTurn uint) {
	hook := dto.HookDTO{
		Type: hookType,
		Resolver: resolver,
		TriggerPerTurn: triggerPerTurn,
		Turns: uint(math.Inf(1)),
	}
	HookMappings[name] = append(HookMappings[name], hook)
}
