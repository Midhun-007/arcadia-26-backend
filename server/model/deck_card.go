package model

import (
	"errors"
	"fmt"

	"github.com/delta/arcadia-backend-v2/server/core"
	"gorm.io/gorm"
)

func (dc *DeckCard) validateDeckRules(tx *gorm.DB) error {
	if dc.Quantity == 0 {
		return errors.New("quantity cannot be 0, delete the record instead")
	}

	// ---- LOAD CARD IF NOT PRESENT ----
	if dc.Card.ID == 0 {
		if err := tx.
			Model(&Card{}).
			Where("id = ?", dc.CardID).
			First(&dc.Card).Error; err != nil {
			return err
		}
	}

	var cards uint
	cardQuery := tx.Model(&DeckCard{}).
		Where("deck_id = ? AND card_id = ?", dc.DeckID, dc.CardID)

	if dc.ID != 0 {
		cardQuery = cardQuery.Where("id <> ?", dc.ID)
	}

	cardQuery.Select("COALESCE(SUM(quantity), 0)").Scan(&cards)

	// ---- PER CARD TYPE LIMITS (UNCHANGED) ----
	if dc.Card.Type == core.SupportCard && cards+dc.Quantity > 3 {
		return fmt.Errorf("deck rule violation: cannot have more than 3 copies of a support card for %d", dc.CardID)
	} else if (dc.Card.Type == core.MiniconCard || dc.Card.Type == core.StrategyCard) && cards+dc.Quantity > 2 {
		return fmt.Errorf("deck rule violation: cannot have more than 2 copies of a %v card for %d", dc.Card.Type, dc.CardID)
	}

	var currCount int64
	deckQuery := tx.Model(&DeckCard{}).Where("deck_id = ?", dc.DeckID)
	if dc.ID != 0 {
		deckQuery = deckQuery.Where("id <> ?", dc.ID)
	}

	if err := deckQuery.
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&currCount).Error; err != nil {
		return err
	}

	if currCount+int64(dc.Quantity) > int64(core.MaxDeckSize) {
		return fmt.Errorf("deck limit reached: cannot have more than %d cards in a deck", core.MaxDeckSize)
	}

	return nil
}

// BeforeCreate Hook
func (dc *DeckCard) BeforeCreate(tx *gorm.DB) (err error) {
	return dc.validateDeckRules(tx)
}

// BeforeUpdate Hook
func (dc *DeckCard) BeforeUpdate(tx *gorm.DB) (err error) {
	// If Quantity isn't being changed, skip the check
	if !tx.Statement.Changed("Quantity") {
		return nil
	}

	return dc.validateDeckRules(tx)
}

type DeckCard struct {
	gorm.Model

	CardID uint `gorm:"not null;index"`
	Card   Card `gorm:"foreignKey:CardID;constraint:OnDelete:CASCADE"`

	DeckID uint `gorm:"not null;index"`
	Deck   Deck `gorm:"foreignKey:DeckID;constraint:OnDelete:CASCADE"`

	Quantity uint `gorm:"not null;default:1"`
}
