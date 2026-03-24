package model

import (
	"gorm.io/gorm"
)

type Minicon struct {
	gorm.Model

	CardID uint `gorm:"not null;index"`
	Card   Card `gorm:"foreignKey:CardID;constraint:OnDelete:CASCADE"`

	Description string `gorm:"type:text;not null"`
	Health      uint   `gorm:"not null"`

	ElementID uint    `gorm:"not null"`
	Element   Element `gorm:"foreignKey:ElementID"`

	// Abilities
	PassiveID uint    `gorm:"not null"`
	Passive   Ability `gorm:"foreignKey:PassiveID"`

	BasicID uint    `gorm:"not null"`
	Basic   Ability `gorm:"foreignKey:BasicID"`

	AdvancedID uint    `gorm:"not null"`
	Advanced   Ability `gorm:"foreignKey:AdvancedID"`

	EliteID uint    `gorm:"not null"`
	Elite   Ability `gorm:"foreignKey:EliteID"`
}
