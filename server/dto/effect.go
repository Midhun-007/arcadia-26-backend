package dto

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"
)

// Effect DTO
type EffectDTO struct {
	ID   				uint        `json:"id"`
	Name 				core.Effect `json:"name"`

	Description string 			`json:"description"`
	Turns       int    			`json:"turns"`
}

// Effect Methods

// Clone
func (effect *EffectDTO) Clone() *EffectDTO {
	if effect == nil {
		return nil
	}

	clone := *effect

	return &clone
}

func ToEffectDTO(effect model.Effect) EffectDTO {
	return EffectDTO{
		ID:          effect.ID,
		Name:        core.Effect(effect.Name),
		Description: effect.Description,
	}
}
