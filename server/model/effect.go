package model

import "gorm.io/gorm"

type Effect struct {
	gorm.Model

	Name					string		`gorm:"type:varchar(255);not null;unique"`
	Description		string		`gorm:"type:text;not null"`
}