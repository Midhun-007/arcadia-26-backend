package dto

import "github.com/delta/arcadia-backend-v2/server/model"

// Avatar DTO
type AvatarDTO struct {
	ID        		uint		`json:"id"`
	Name       	 	string	`json:"name"`
	Description 	string	`json:"description"`
	Cost					uint		`json:"cost"`
	ImageLink    	string	`json:"imageLink"`
}

// Model -> DTO
func ToAvatarDTO(avt model.Avatar) AvatarDTO{
	return AvatarDTO{
		ID : avt.ID,
		Name : avt.Name,
		Description : avt.Description,
		Cost : avt.Cost,
		ImageLink : avt.ImageLink,
	}
}

