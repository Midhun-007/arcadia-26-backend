package actions

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
)

func DeadAir(turns int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.State == nil {
			return errors.New("missing state")
		}

		eventActions := []dto.Resolver{}
		board := append(ctx.Caster.Board, ctx.Defender.Board...)
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}

			eventActions = append(eventActions,
				AddEffect(&card.Minicon, begin.Effects[core.Suffocate], turns),
			)
		}
		return ExecuteActions(ctx, eventActions)
	}
}

func IronRot(ctx *dto.EventDTO) error {
	if ctx.State == nil {
		return errors.New("missing state")
	}

	eventActions := []dto.Resolver{}
	board := append(ctx.Caster.Board, ctx.Defender.Board...)
	for _, card := range board {
		if card == nil || card.Minicon == nil {
			continue
		}

		shield := card.Minicon.Shield
		eventActions = append(eventActions,
			ModifyShield(&card.Minicon, -int(shield)),
		)
	}
	return ExecuteActions(ctx, eventActions)
}

func ManaTide(delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.State == nil {
			return errors.New("missing state")
		}

		eventActions := []dto.Resolver{}
		board := append(ctx.Caster.Board, ctx.Defender.Board...)
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}

			eventActions = append(eventActions,
				ModifyCharge(&card.Minicon, delta),
			)
		}
		return ExecuteActions(ctx, eventActions)
	}
}

func SolarFlare(delta int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.State == nil {
			return errors.New("missing state")
		}

		eventActions := []dto.Resolver{}
		board := append(ctx.Caster.Board, ctx.Defender.Board...)
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}

			eventActions = append(eventActions,
				ModifyHealth(&card.Minicon, -delta),
			)
		}
		return ExecuteActions(ctx, eventActions)
	}
}

var GlobalEvents = []dto.Resolver{
	DeadAir(2),
	IronRot,
	ManaTide(1),
	SolarFlare(10),
}
