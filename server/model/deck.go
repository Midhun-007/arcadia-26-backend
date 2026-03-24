package model

import (
	"errors"

	"gorm.io/gorm"
)

func (d *Deck) ValidateDeck(tx *gorm.DB) error {
	var deckCount uint
	tx.Model(&DeckCard{}).
    Where("player_id = ?", d.PlayerID).
		Select("COALESCE(SUM(quantity), 0)").Scan(&deckCount)

	if deckCount > 5 {
		return errors.New("User Cannot have More than 5 Decks")
	}	
	return nil
}

type Deck struct {
	gorm.Model

	PlayerID uint   `gorm:"not null;index"`
	Player   User   `gorm:"foreignKey:PlayerID;constraint:OnDelete:CASCADE"`
	DeckName string `gorm:"not null"`
}
