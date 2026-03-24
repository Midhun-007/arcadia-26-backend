package dto

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"
)

// Attack DTO
type AbilityDTO struct {
	ID   uint            `json:"id"`
	Name string          `json:"name"`
	Type core.AttackType `json:"type"`
	Cost uint            `json:"cost"`
	Text string          `json:"text"`
}

// Model -> DTO
func ToAbilityDTO(abls []model.Ability) []AbilityDTO{
	abilities := []AbilityDTO{}
	for _, abl := range abls {
		abilities = append(abilities, AbilityDTO{
			ID : 		abl.ID,
			Name : 	abl.Name,
			Type : 	abl.Type,
			Cost : 	abl.Cost,
			Text : 	abl.Text,
		})
	}
	return abilities
}
