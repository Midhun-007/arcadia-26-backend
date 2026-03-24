package model

import "gorm.io/gorm"

// dungeon master is no other than a normal player.
// there will be a couple of players in the user table that will be dungeon masters
// they will have a minicon that will be rewarded to the player if they win the dungeon
// the dungeon master will have a dungeon id that will be used to get the dungeon details
type DungeonMaster struct {
	gorm.Model
	DungeonID 		uint `gorm:"not null;uniqueIndex"`

	UserID 				uint `gorm:"not null"`
	User  				User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`

	RewardCardID 	uint `gorm:"not null"`
	RewardCard   	Card `gorm:"foreignKey:RewardCardID;constraint:OnDelete:CASCADE"`
}