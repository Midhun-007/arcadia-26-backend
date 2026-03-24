package model

import (
	"time"
	"gorm.io/gorm"
)

type MarketState struct {
	gorm.Model
	UserID          uint    `gorm:"unique;not null;index"`
	StrategyCardID []int64 `gorm:"serializer:json;type:json"`
	SupportCardID  []int64 `gorm:"serializer:json;type:json"`
	MiniconCardID  []int64 `gorm:"serializer:json;type:json"`

	RefreshTime time.Time `gorm:"index"`
}