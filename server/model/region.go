package model

import (
	"gorm.io/gorm"
)

type Region struct {
	gorm.Model
	Name          string `gorm:"not null; unique"`
	Description   string `gorm:"not null;"`
	CatchPhrase   string `gorm:"not null;"`
	TravelMessage string `gorm:"not null;"`
}
