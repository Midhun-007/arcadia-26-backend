package model

import (
	"gorm.io/gorm"
)

type Avatar struct {
	gorm.Model

	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"required;unique"`
	Description string `gorm:"required;"`
	Cost        uint   `gorm:"default:100;"`
	ImageLink   string `gorm:"required;"`
}
