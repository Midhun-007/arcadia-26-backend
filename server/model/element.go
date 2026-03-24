package model

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"gorm.io/gorm"
)

type Element struct {
	gorm.Model
	
	Name		core.ElementName	`gorm:"type:varchar(20);not null;uniqueIndex"`
	Description	string				`gorm:"type:text;not null"`
}