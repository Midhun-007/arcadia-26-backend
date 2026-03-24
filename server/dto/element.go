package dto

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"
)

// Element DTO
type ElementDTO struct {
	ID					uint								`json:"id"`
	Name				core.ElementName		`json:"name"`
	Description	string							`json:"description"`
}

// Model -> DTO
func ToElementDTO(elm model.Element) ElementDTO{
	return ElementDTO{
		ID : elm.ID,
		Name : elm.Name,
		Description: elm.Description,
	}
}