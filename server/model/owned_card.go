package model

import (
	"gorm.io/gorm"
)

type OwnedCard struct {
	gorm.Model

	PlayerID 	uint 	`gorm:"not null;index"`
	Player   	User 	`gorm:"foreignKey:PlayerID;constraint:OnDelete:CASCADE"`

	CardID 		uint 	`gorm:"not null;index"`
	Card   		Card 	`gorm:"foreignKey:CardID;constraint:OnDelete:CASCADE"`
	
	Quantity 	uint 	`gorm:"not null;default:1"`
}
