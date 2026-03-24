package model

import (
	"gorm.io/gorm"
)

type Lootbox struct {
	gorm.Model
	Coins uint `gorm:"required; not null; default: 500"` // Amount of Coins it unlocks	
}

type GeneratedLootbox struct {
	gorm.Model
	IsOpen bool `gorm:"default:false"` // Is the lootbox open?

	// Relations
	UserID    uint    `gorm:"not null; uniqueIndex:user_lootbox"`
	User      User    `gorm:"foreignKey:UserID;"`
	LootboxID uint    `gorm:"not null; uniqueIndex:user_lootbox"`
	Lootbox   Lootbox `gorm:"foreignKey:LootboxID;"`
}