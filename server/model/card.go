package model

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"gorm.io/gorm"
)

type Card struct {
	gorm.Model

	Name		string			`gorm:"type:varchar(31);not null;uniqueIndex"`
	Rarity		core.Rarity		`gorm:"not null"`
	Type		core.CardType	`gorm:"not null"`

	Description	string			`gorm:"type:text;not null"`
	ImageLink	string			`gorm:"not null"`
	MaxCount	uint			`gorm:"not null;default:1"`
}