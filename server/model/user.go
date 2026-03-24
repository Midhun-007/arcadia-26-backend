package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	LastLogin     string `gorm:"type:varchar(11);not null;default:1970-01-01"`
	CurrentDeckID uint   `gorm:"default:0;"`

	// User
	Username      string `gorm:"unique"`
	Trophies      uint    `gorm:"not null;"`
	XP            uint   `gorm:"default:0;"`
	Coins         uint   `gorm:"default:5000;"`
	ReferralCode  string `gorm:"default:'';"`
	IsBanned      bool   `gorm:"default:false;"`
	Violations    float64 `gorm:"default:0;"`

	// Other Details
	Email      string `gorm:"required;unique"`
	Name       string `gorm:"required;"`
	FormFilled bool   `gorm:"default:false;"`
	College    string `gorm:"default:null;"`
	Contact    string `gorm:"default:null;"`

	AvatarID     uint   `gorm:"default:1;"`
	Avatar       Avatar `gorm:"foreignKey:AvatarID;"`
	IsFirstLogin bool   `gorm:"default:true;"`
}
