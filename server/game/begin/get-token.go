package begin

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

var Tokens = map[core.Minicon]dto.CardDTO{}

// Get Creatable Minicon Data
func GetTokens(tx *gorm.DB) error {
	var cards []model.Card
	err := tx.Model(&model.Card{}).Where("id IN ?", core.TokenNames).
		Scan(&cards).Error

	if err != nil {
		return err
	}

	for _, card := range cards {
		minicon, err := GetMinicon(tx, card)
		if err != nil {
			return err
		}
		miniconDetails := dto.ToMiniconDTO(minicon)
		Tokens[core.Minicon(miniconDetails.ID)] = dto.ToCardDTO(card, &miniconDetails)
	}
	return nil
}
