package dto

import "github.com/delta/arcadia-backend-v2/server/core"

type HookDTO struct {
	PlayerID				uint							`json:"playerID"`
	EntityID				uint							`json:"entityID"`
	Type						core.HookType			`json:"type"`
	Resolver				PassiveResolver		`json:"resolver"`
	TriggerCount		uint							`json:"triggerCount"`
	TriggerPerTurn	uint							`json:"triggerPerTurn"`

	Turns						uint							`json:"turns"`
}

// HookManager Type
type HookManager map[core.HookType][]*HookDTO

func (hm *HookManager) Clone() *HookManager {
	if hm == nil {
		return nil
	}

	clone := make(HookManager, len(*hm))

	for hookType, hooks := range *hm {
		if hooks == nil {
			clone[hookType] = nil
			continue
		}

		newHooks := make([]*HookDTO, len(hooks))
		for i, hook := range hooks {
			if hook == nil {
				continue
			}
			h := *hook
			newHooks[i] = &h
		}
		clone[hookType] = newHooks
	}

	return &clone
}