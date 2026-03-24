package begin

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

// Get Minicon Data
func GetMinicon(tx *gorm.DB, dbCard model.Card) (model.Minicon, error) {
	// If Card is a Minicon
	var minicon model.Minicon

	err := tx.Model(&model.Minicon{}).
		Preload("Element").
		Preload("Passive").
		Preload("Basic").
		Preload("Advanced").
		Preload("Elite").
		Where("card_id = ?", dbCard.ID).
		First(&minicon).Error

	if err != nil {
		return model.Minicon{}, errors.New("failed to retrieve minicon data")
	}

	return minicon, nil
}
