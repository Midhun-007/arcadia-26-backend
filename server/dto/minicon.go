package dto

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"
)

// Minicon DTO
type MiniconDTO struct {
	ID        uint `json:"id"`
	Charge    uint `json:"charge"`
	Shield    uint `json:"shield"`
	Health    uint `json:"health"`
	MaxHealth uint `json:"maxHealth"`

	Element   ElementDTO   `json:"element"`
	Abilities []AbilityDTO `json:"abilities"`
	Effects   []*EffectDTO `json:"effects"`
}

// Model -> DTO
func ToMiniconDTO(minicon model.Minicon) MiniconDTO {
	return MiniconDTO{
		ID:							minicon.ID,
		Charge:         0,
		Shield:         0,
		Health:					minicon.Health,
		MaxHealth: 			minicon.Health,      

		Element: 				ToElementDTO(minicon.Element),
		Abilities: 			ToAbilityDTO([]model.Ability{
			minicon.Passive, minicon.Basic,
			minicon.Advanced, minicon.Elite,
		}),
		Effects: 				[]*EffectDTO{},
	}
}

// Minicon Methods

// Check Effect
func (minicon *MiniconDTO) CheckEffect(name core.Effect) bool {
	for _, effect := range minicon.Effects {
		if effect.Name == name {
			return true
		}
	}
	return false
}

// Clone
func (minicon *MiniconDTO) Clone() *MiniconDTO {
	if minicon == nil {
		return nil
	}

	clone := MiniconDTO{
		ID:					minicon.ID,
		Charge: 		minicon.Charge,
		Shield:			minicon.Shield,
		Health:			minicon.Health,
		MaxHealth: 	minicon.MaxHealth,

		Element:		minicon.Element,
		Abilities:	make([]AbilityDTO, len(minicon.Abilities)),
		Effects:		[]*EffectDTO{},
	}
	copy(clone.Abilities, minicon.Abilities)

	for _, effect := range minicon.Effects {
		clone.Effects = append(clone.Effects, effect.Clone())
	}

	return &clone
}

func (minicon *MiniconDTO) HasPassive() bool {
	if minicon == nil {
		return false
	}

	for _, ability := range minicon.Abilities {
		if ability.Type == core.PassiveAbility {
			return true
		}
	}
	return false
}