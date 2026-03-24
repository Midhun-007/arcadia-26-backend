package begin

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

var Effects = map[core.Effect]dto.EffectDTO{}

// Get Effects Data
func GetEffects(tx *gorm.DB) error {
	var effects []model.Effect

	err := tx.Model(&model.Effect{}).Scan(&effects).Error
	if err != nil {
		return err;
	}

	for _, effect := range effects {
		Effects[core.Effect(effect.Name)] = dto.ToEffectDTO(effect)
	}
	
	return nil
}