package strategy

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : End your Turn Immediately. Can Attack <attack> times next turn.
func FalseInitiative(attack int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}
		if err := actions.EndTurn(ctx); err != nil {
			return err
		}
		resolver := func(ctx *dto.EventDTO) error {
			ctx.Caster.Metadata.Attacks = attack
			return nil
		}
		cardActions := []dto.Resolver { actions.AddJob(resolver, 1) }
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Convert each shield you have into <damage> Damage this Turn.
func PivotFormation(damage int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		shield := 0
		cardActions := []dto.Resolver{}
		for _, card := range ctx.Caster.Board {
			if card ==  nil || card.Minicon == nil {
				continue
			}
			shield += int(card.Minicon.Shield)
			cardActions = append(cardActions, 
				actions.ModifyShield(&card.Minicon, -int(card.Minicon.Shield)))
		}
		ctx.Caster.Metadata.BonusAttack += (damage * shield)
		return actions.ExecuteActions(ctx, cardActions)
	}
}