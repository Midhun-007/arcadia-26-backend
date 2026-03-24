package strategy

import (
	"errors"
	"math/rand"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
)

// Text : Discard <discard> cards to Draw <card> cards
func ReconstructSequence(discard int, card int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		targets, err := dto.FilterTargets(ctx, core.CastHand) 
		if err != nil {
			return err
		}

		cardActions := []dto.Resolver{
			actions.DiscardCards(ctx.Caster, targets, discard),
			actions.DrawCards(ctx.Caster, card, true),
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Swap the Leftmost Card in your Hand with a Random Card in the Opponent's Hand.
func MysticExchange() dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("mystic exchange : missing caster")
		} else if ctx.Defender == nil {
			return errors.New("mystic exchange : missing defender")
		} else if len(ctx.Caster.Hand) == 0 {
			return errors.New("mystic exchange : empty caster hand")
		}else if len(ctx.Defender.Hand) == 0 {
			return errors.New("mystic exchange : empty defender hand")
		}

		// Leftmost Card
		LeftCardSlot := uint(0)

		// Random Defender Card
		RandomCardSlot := uint(rand.Intn(len(ctx.Defender.Hand)))
		RandomCard := ctx.Defender.Hand[RandomCardSlot]

		ctx.Defender.Hand[RandomCardSlot] = ctx.Caster.Hand[LeftCardSlot]
		ctx.Caster.Hand[LeftCardSlot] = RandomCard
		return nil
	}
}

// Text : Select <count> Non Minicon Card from your Opponent’s Discard Pile and add it to your hand
func DumpsterDiving(count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil || ctx.Defender == nil {
			return errors.New("missing players")
		}

		availableHand := int(ctx.Caster.MaxHandSize) - len(ctx.Caster.Hand)
		available := min(count, availableHand)

		targets, err := dto.FilterTargets(ctx, core.DefDiscard) 
		if err != nil {
			return err
		}

		finalDiscard := []*dto.CardDTO{}
		cardCount := 0
		for _, card := range ctx.Defender.Discard {
			if cardCount >= available {
				finalDiscard = append(finalDiscard, card)
				continue
			}

			isTarget := false
			if (card.Type != core.MiniconCard) {
				for _, target := range targets {
					if target.EntityID == card.EntityID {
						isTarget = true
						break
					}
				}
			}
			if (isTarget) {
				ctx.Caster.Hand = append(ctx.Caster.Hand, card)
				cardCount++
			} else {
				finalDiscard = append(finalDiscard, card)
			}
		}
		ctx.Defender.Discard = finalDiscard
		return nil
	}
}

// Text : Flip a Coin, If Heads Draw <draw> Cards, If Tails Discard <discard> Card.
func GamblersSequence(draw int, discard int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		coin := rand.Intn(2)
		cardActions := []dto.Resolver{}

		targets, err := dto.FilterTargets(ctx, core.CastHand) 
		if err != nil {
			return err
		}

		if coin == 0 {
			cardActions = append(cardActions, 
				actions.DrawCards(ctx.Caster, draw, true))
		} else {
			cardActions = append(cardActions, 
				actions.DiscardCards(ctx.Caster, targets, discard))
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}

// Text : Shuffle your Hand into your Deck and Draw the Same Number of Cards.
func AstrologicalDrift() dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if ctx.Caster == nil {
			return errors.New("missing caster")
		}

		inHand := len(ctx.Caster.Hand)
		ctx.Caster.Deck = append(ctx.Caster.Deck, ctx.Caster.Hand...)
		ctx.Caster.Hand = []*dto.CardDTO{}

		cardActions := []dto.Resolver{
			actions.Shuffle(ctx.Caster),
			actions.DrawCards(ctx.Caster, inHand, true),
		}
		return actions.ExecuteActions(ctx, cardActions)
	}
}
