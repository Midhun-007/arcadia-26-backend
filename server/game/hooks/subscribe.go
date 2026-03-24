package hooks

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Subscribe a Minicon
func Subscribe(ctx *dto.EventDTO, playerID uint, entityID uint, name core.Minicon) error {
	if ctx == nil || ctx.HookManager == nil {
		return errors.New("hooks manager missing")
	}
	manager := ctx.HookManager
	for _, hook := range HookMappings[name] {
		if len((*manager)[hook.Type]) == 0 {
			(*manager)[hook.Type] = []*dto.HookDTO{};
		}
		hook.PlayerID = playerID
		hook.EntityID = entityID
		hook.TriggerCount = hook.TriggerPerTurn
		(*manager)[hook.Type] = append((*manager)[hook.Type], &hook)
	}
	return nil
}

// Unsubscribe an Entity ID
func UnSubscribe(ctx *dto.EventDTO, entityID uint) error {
	if ctx == nil || ctx.HookManager == nil {
		return errors.New("hooks manager missing")
	}
	manager := ctx.HookManager
	for key, hooks := range *manager {
		finalHooks := []*dto.HookDTO{}
		for i := range hooks {
			hook := hooks[i]
			if hook.EntityID != entityID {
				finalHooks = append(finalHooks, hook)
			}
		}
		(*manager)[key] = finalHooks
	}
	return nil
}