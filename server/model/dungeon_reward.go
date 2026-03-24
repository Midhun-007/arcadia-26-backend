package model

import "gorm.io/gorm"

type DungeonReward struct {
	gorm.Model

	DungeonMasterID uint          `gorm:"not null;index" json:"dungeonMasterID"`
	DungeonMaster   DungeonMaster `gorm:"foreignKey:DungeonMasterID;references:ID"`

	CardObtained bool `json:"cardObtained"`
	PlayerID     uint `gorm:"not null" json:"playerID"`
}
