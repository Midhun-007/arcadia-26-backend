package actions

import (
	"errors"
	"math/rand"
	"slices"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/hooks"
	"github.com/delta/arcadia-backend-v2/utils"
)

// Checks and Alters the Count of Minicons
func CountMinicons(player *dto.PlayerDTO, cards []*dto.CardDTO, count *int,
	element *core.ElementName) error {
	if player == nil {
		return errors.New("missing player")
	}
	
	activeSlots := 0
	for _, card := range player.Board {
		if card != nil {
			if element == nil {
				activeSlots++
			} else if card.Minicon.Element.Name == *element {
				activeSlots++
			}
		}
	}

	*count = min(*count, activeSlots)
	if len(cards) < *count {
		return errors.New("insufficient minicons")
	}
	return nil
}

// Shuffle Deck
func Shuffle(player *dto.PlayerDTO) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		c := player.Deck
		rand.Shuffle(len(c), func(i, j int) {
			c[i], c[j] = c[j], c[i]
		})
		return nil
	}
}

// Draw Cards from Deck
func DrawCards(player *dto.PlayerDTO, count int, isResolver bool) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		inHand := len(player.Hand)
		available := int(player.MaxHandSize) - inHand
		if available <= 0 {
			return nil
		}

		if count > available {
			count = available
		}

		if count > len(player.Deck) {
			count = len(player.Deck)
		}

		cards := []*dto.CardDTO{}
		for i := range player.Deck[:count] {
			cards = append(cards, player.Deck[i])
		}

		player.Hand = append(player.Hand, cards...)
		player.Deck = player.Deck[count:]

		if isResolver {
			return hooks.Trigger(ctx, core.OnCardDraw, count)
		}
		return nil
	}
}

// Discard Card from Hand
func DiscardCards(player *dto.PlayerDTO, cards []*dto.CardDTO, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		if len(player.Hand) < len(cards) || len(cards) < count {
			return errors.New("insufficient cards to discard")
		}

		FinalHand := []*dto.CardDTO{}
		for _, card := range player.Hand {
			if count > 0 && slices.Contains(cards, card) {
				player.Discard = append(player.Discard, card)
				count--
			} else {
				FinalHand = append(FinalHand, card)
			}
		}

		if count > 0 {
			return errors.New("failed to find the cards to discard")
		}

		player.Hand = FinalHand
		return nil
	}
}

// Play Minicons from Deck
func PlayMiniconCards(player *dto.PlayerDTO, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		availableSlots := []int{}
		for idx, card := range player.Board {
			if card == nil {
				availableSlots = append(availableSlots, idx)
			}
		}

		available := len(availableSlots)
		if available <= 0 {
			return nil
		}

		if count > available {
			count = available
		}

		// Create a New Deck Object
		FinalDeck := []*dto.CardDTO{}
		drawn := 0
		for _, card := range player.Deck {
			if card.Minicon != nil && drawn < count {
				slotIndex := availableSlots[drawn]
				player.Board[slotIndex] = card

				// Subscribe the Minicon
				hooks.Subscribe(ctx, player.ID, card.EntityID, core.Minicon(card.Minicon.ID))
				drawn++
				continue
			} else {
				FinalDeck = append(FinalDeck, card)
			}
		}
		player.Deck = FinalDeck
		return nil
	}
}

// Create Minicon
func CreateMinicon(player *dto.PlayerDTO, card dto.CardDTO, count int) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		availableSlots := []int{}
		for idx, card := range player.Board {
			if card == nil {
				availableSlots = append(availableSlots, idx)
			}
		}
		
		if len(availableSlots) <= 0 {
			return nil
		}

		count = min(count, len(availableSlots))
		for i := 0; i < count; i++ {
			slotIndex := availableSlots[i]
			clone := card.Clone()
			if clone.Minicon == nil {
				utils.Criticalf("token initialization error")
				return errors.New("token initialization error")
			}
		
			clone.EntityID = player.NextEntityID
			player.Board[slotIndex] = &clone
			player.NextEntityID++

			// Subscribe the Minicon
			hooks.Subscribe(ctx, player.ID, clone.EntityID, core.Minicon(clone.Minicon.ID))
		}
		return nil
	}
}

// Play a Card
func PlayCard(player *dto.PlayerDTO, entityID uint) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		if len(player.Hand) == 0 {
			return errors.New("player has an empty hand")
		}

		finalHand := []*dto.CardDTO{}
		isCard := false 
		for _, card := range player.Hand {
			if card.EntityID == entityID {
				if card.Minicon != nil {
					slotIndex := -1
					for idx, card := range player.Board {
						if card == nil {
							slotIndex = idx
							break
						}
					}

					if slotIndex == -1 {
						return errors.New("insufficient slots for minicon")
					}
					player.Board[slotIndex] = card

					// Subscribe the Minicon
					hooks.Subscribe(ctx, player.ID, card.EntityID, core.Minicon(card.Minicon.ID))
				} else {
					player.Discard = append(player.Discard, card)
				}
				isCard = true
			} else {
				finalHand = append(finalHand, card)
			}
		}
		player.Hand = finalHand
		if !isCard {
			return errors.New("card not in hand")
		}
		return nil
	}
}

// Retreat Minicon To Hand
func RetreatMinicon(player *dto.PlayerDTO, entityID uint) dto.Resolver {
	return func(ctx *dto.EventDTO) error {
		if player == nil {
			return errors.New("missing player")
		}

		board := player.Board
		slotIndex := -1
		finalBoard := []*dto.CardDTO{}
		for i, card := range board {
			if card != nil && card.EntityID == entityID {
				slotIndex = i
				finalBoard = append(finalBoard, nil)
			} else {
				finalBoard = append(finalBoard, card)
			}
		}
		if slotIndex == -1 {
			return errors.New("slot not found for given player")
		}

		player.Board = finalBoard
		card := board[slotIndex]
		if card.Minicon == nil {
			return errors.New("no minicon in card")
		}

		if len(player.Hand) >= int(player.MaxHandSize) {
			return errors.New("hand is full. cannot retreat minicon")
		} else {
			player.Hand = append(player.Hand, card)
		}
		return nil
	}
}

