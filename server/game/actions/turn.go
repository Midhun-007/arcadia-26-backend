package actions

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/hooks"
)

func GetGlobalEvent(ctx *dto.EventDTO) (uint, error) {
	if ctx.State == nil {
		return 0, errors.New("missing state")
	}

	if ctx.State.Turn % 4 != 0 || ctx.State.Turn == 0 {
		return 0, nil
	}
	RandomEvent := rand.Intn(len(GlobalEvents))
	return uint(RandomEvent + 1), ExecuteActions(ctx, []dto.Resolver{ GlobalEvents[RandomEvent] })
}

// Start of the Turn
func StartTurn(ctx *dto.EventDTO) error {
	GlobalEventID, err := GetGlobalEvent(ctx)
	if err != nil {
		return err
	}
	ctx.State.GlobalEventID = GlobalEventID

	for key, hooks := range *ctx.State.HookManager {
		finalHooks := []*dto.HookDTO{}
		for i := range hooks {
			hook := hooks[i]
			hook.TriggerCount = hook.TriggerPerTurn
			if hook.PlayerID == ctx.Caster.ID {
				hook.Turns--
			}

			if hook.Turns != 0 {
				finalHooks = append(finalHooks, hook)
			}
		}
		(*ctx.State.HookManager)[key] = finalHooks
	}

	targets := []*dto.CardDTO{}
	for _, card := range ctx.Caster.Board {
		if card == nil {
			continue
		}
		minicon := card.Minicon
		for _, effect := range minicon.Effects {
			effect.Turns--
		}
		targets = append(targets, card)
	}

	if len(targets) > 0 {
		RandomSlot := uint(rand.Intn(len(targets)))
		target := targets[RandomSlot]
		if err := ModifyCharge(&target.Minicon, 2)(ctx); err != nil {
			return err
		}
	}

	if len(ctx.Caster.Deck) == 0 {
		ctx.State.GameOver.IsOver = true
		return nil
	}
	DrawCards(ctx.Caster, 1, false)(ctx)
	ctx.Caster.DispatchJobs(ctx)
	return hooks.Trigger(ctx, core.AtTurnStart, 1) // Trigger Hook
}

// End of the Turn
func EndTurn(ctx *dto.EventDTO) error {
	// End Turn Effect
	for _, card := range ctx.Caster.Board {
		if card == nil {
			continue
		}

		minicon := card.Minicon
		FinalEffects := []*dto.EffectDTO{}
		for _, effect := range minicon.Effects {
			if effect.Name == core.Suffocate { // Suffocate
				ModifyHealth(&minicon, -core.SuffocateDamage)(ctx)
			}
			if effect.Turns > 0 {
				FinalEffects = append(FinalEffects, effect)
			}
		}
		minicon.Effects = FinalEffects
	}

	ctx.State.Turn++ // Increment Turn
	if ctx.Caster.Metadata.IsAttack {
		hooks.Trigger(ctx, core.OnNoAttack, 1)
	}

	ctx.Caster.ResetMetadata()
	if err := hooks.Trigger(ctx, core.AtTurnEnd, 1); err != nil {
		return err
	} // Trigger Hook

	startCtx := &dto.EventDTO{
		State:       ctx.State,
		Caster:      ctx.Defender,
		Defender:    ctx.Caster,
		HookManager: ctx.HookManager,
		Targets:     []*dto.TargetDTO{},
	} // Minimal Context
	return StartTurn(startCtx)
}

func CheckEndGame(ctx *dto.EventDTO) {
	if ctx.Caster.GetBoardSize() != 0 && 
		ctx.Defender.GetBoardSize() != 0 {
		return
	}

	if ctx.Caster.GetBoardSize() == 0 {
		for _, card := range ctx.Caster.Hand {
			if card == nil || card.Minicon == nil || card.Type != core.MiniconCard {
				continue
			}
			PlayCard(ctx.Caster, card.EntityID)
			return
		}
	} else {
		for _, card := range ctx.Defender.Hand {
			if card == nil || card.Minicon == nil || card.Type != core.MiniconCard {
				continue
			}
			PlayCard(ctx.Defender, card.EntityID)
			return
		}
	}
	ctx.State.GameOver.IsOver = true
}
