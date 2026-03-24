package strategy

import (
	"math/rand"
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Sacrifice <pc> Health on <count> Minicon to reduce its Basic attack cost by <cost>.
func CountermindGambit(pc float64, count int, cost int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		targets, err := dto.FilterTargets(ctx, core.CastBoard)
		if err != nil {
			return err
		}

		err = actions.CountMinicons(ctx.Defender, targets, &count, nil)
		if err != nil {
			return err
		}

		cardActions := []dto.Resolver{}
		for i := 0; i < count; i++ {
			target := &targets[i].Minicon
			cardActions = append(cardActions,
				func(ctx *dto.EventDTO) error {
					delta := float64((*target).Health) * pc;
					return actions.ModifyHealth(target, -int(delta))(ctx)
				},
				func(ctx *dto.EventDTO) error {
					for _, ability := range (*target).Abilities {
						if ability.Type == core.BasicAttack {
							ability.Cost--
						}
					}
					return nil
				},
			)
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Get <charge> Charge on all Friendly Minicons. Cannot Attack this Turn.
func RechargePulse(charge int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		cardActions := []dto.Resolver{}
		for _, card := range ctx.Caster.Board {
			if card != nil && card.Minicon != nil {
				cardActions = append(cardActions, 
					actions.ModifyCharge(&card.Minicon, charge))
			}
		}
		ctx.Caster.Metadata.Attacks = 0
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : End your Turn Immediately, gain <charge> Charge on a Random Minicon Next Turn.
func TurnSkipTether(charge int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}	
		
		resolver := func(ctx *dto.EventDTO) error {
			targets := []*dto.MiniconDTO{}
			for _, card := range ctx.Caster.Board {
				if card != nil && card.Minicon != nil {
					targets = append(targets, card.Minicon)
				}
			}

			if len(targets) == 0 {
				return nil
			}

			RandomSlot := uint(rand.Intn(len(targets)))
			target := targets[RandomSlot]

			return actions.ModifyCharge(&target, charge)(ctx)
		}

		cardActions := []dto.Resolver{
			func(ctx *dto.EventDTO) error {
				return actions.EndTurn(ctx)
			}, 
			actions.AddJob(resolver, 1),
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
