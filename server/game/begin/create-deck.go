package begin

import (
	"errors"
	"fmt"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

// Get Deck Cards from DB
func GetDeckCards(tx *gorm.DB, deckID uint) (map[uint]int, error) {
	var values []struct {
		CardID   uint
		Quantity int
	}

	// Query Database
	err := tx.Table("deck_cards").
		Select("card_id, quantity").
		Where("deck_id = ?", deckID).
		Scan(&values).Error

	if err != nil {
		return nil, errors.New("failed to retrieve deck cards")
	}

	// Map of Card ID to Quantity
	deckCards := make(map[uint]int)
	for _, value := range values {
		deckCards[value.CardID] = value.Quantity
	}

	return deckCards, nil
}

// Create Deck
func CreateDeck(tx *gorm.DB, deckID uint, isRed bool) ([]*dto.CardDTO, error) {

	deckCards, err := GetDeckCards(tx, deckID)
	if err != nil {
		return nil, err
	}

	// Extract CardIDs
	cardIDs := make([]uint, 0, len(deckCards))
	for id := range deckCards {
		cardIDs = append(cardIDs, id)
	}

	dbCards := make([]model.Card, 0, len(cardIDs))
	err = tx.Where("id IN ?", cardIDs).Find(&dbCards).Error

	if err != nil {
		return nil, errors.New("failed to retrieve card data")
	}

	cards := make([]*dto.CardDTO, 0, len(cardIDs))
	for _, dbCard := range dbCards {
		var minicon model.Minicon
		if dbCard.Type == "minicon" { // If Card is a Minicon
			var err error
			minicon, err = GetMinicon(tx, dbCard)

			if err != nil {
				return nil, err
			}
		}

		quantity := deckCards[dbCard.ID]
		for i := 0; i < quantity; i++ {
			var miniconPtr *dto.MiniconDTO
			if dbCard.Type == "minicon" {
				details := dto.ToMiniconDTO(minicon)
				miniconPtr = &details
			}

			// Entity ID
			entityID := uint(len(cards)) + 1
			if isRed {
				entityID += 100
			}

			cards = append(cards, &dto.CardDTO{
				ID:          dbCard.ID,
				EntityID: 	 entityID,
				Name:        dbCard.Name,
				Rarity:      dbCard.Rarity,
				Type:        dbCard.Type,
				Description: dbCard.Description,
				ImageLink:   dbCard.ImageLink,

				Minicon: miniconPtr,
			})
		}
	}
	if len(cards) != int(core.MaxDeckSize) {
		return nil, fmt.Errorf("deck does not have %d cards. it has %d cards", core.MaxDeckSize, len(cards))
	}
	return cards, nil
}
