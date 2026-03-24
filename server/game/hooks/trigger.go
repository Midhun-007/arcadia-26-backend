package hooks

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func Trigger(ctx *dto.EventDTO, hookType core.HookType, count int) error {
	if ctx == nil || ctx.HookManager == nil {
		return errors.New("missing hook manager")
	}

	hooks := (*ctx.HookManager)[hookType]
	for i := range hooks {
		hook := hooks[i]
		if hook.PlayerID != ctx.Caster.ID || hook.TriggerCount <= 0 {
			continue
		}

		for _, card := range ctx.Caster.Board {
			if card == nil || card.Minicon == nil || card.EntityID != hook.EntityID {
				continue
			}

			if card.Minicon.CheckEffect(core.Bind) {
				continue
			}

			count = min(count, int(hook.TriggerCount))
			if card.Minicon.CheckEffect(core.Runes) {
				count *= 2
			}
			for i := 0; i < count; i++ {
				if err := hook.Resolver(ctx, card); err != nil {
					return err
				}
				if (hook.TriggerCount > 0) {
					hook.TriggerCount--
				}
			}
			break
		}
	}
	return nil
}
