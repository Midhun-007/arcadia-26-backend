package helper

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

func BuildDeck(deckID uint, cards map[uint]uint) []model.DeckCard {
	var deckCards []model.DeckCard
	for cardID, quantity := range cards {
		deckCards = append(deckCards, model.DeckCard{
			DeckID:   deckID,
			CardID:   cardID,
			Quantity: quantity,
		})
	}
	return deckCards
}

func ObtainCards(playerID uint, cards map[uint]uint) []model.OwnedCard {
	var ownedCards []model.OwnedCard
	for cardID, quantity := range cards {
		ownedCards = append(ownedCards, model.OwnedCard{
			PlayerID: playerID,
			CardID:   cardID,
			Quantity: quantity,
		})
	}
	return ownedCards
}

func CreateDeck(tx *gorm.DB, playerID uint, deck core.DeckInfo) (uint, error) {
	userDeck := model.Deck{
		PlayerID: playerID,
		DeckName: deck.Name,
	}

	if err := tx.Create(&userDeck).Error; err != nil {
		return 0, err
	}

	ownedCards := ObtainCards(playerID, deck.Cards)
	if err := tx.Create(&ownedCards).Error; err != nil {
		return 0, err
	}

	deckCards := BuildDeck(userDeck.ID, deck.Cards)
	if err := tx.Create(&deckCards).Error; err != nil {
		return 0, err
	}

	return userDeck.ID, nil
}
