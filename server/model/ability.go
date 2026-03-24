package model

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"gorm.io/gorm"
)

type Ability struct {
	gorm.Model

	Name		string     			`gorm:"not null"`
	Type		core.AttackType `gorm:"not null"`
	Cost		uint	   				`gorm:"not null"` // Passive Abilities have 0 Cost

	Text		string     			`gorm:"type:text;not null"`
}

