package model 
import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"time"
)

type MatchHistory struct {
	MatchID uint `gorm:"primaryKey"`

	// Match Info
	MatchType core.MatchType `gorm:"type:varchar(20);not null"`

	// Player 1
	Player1ID     uint `gorm:"not null;index"`
	Player1       User `gorm:"foreignKey:Player1ID"`

	// Player 2 (nullable for bots)
	Player2ID     uint	`gorm:"index"`
	Player2       User `gorm:"foreignKey:Player2ID"`

	// Match Result
	Result uint `gorm:"not null"` // 0 → Player1 wins, 1 → Player2 wins

	// Rewards
	WinnerTrophies uint `gorm:"not null"`
	LoserTrophies  uint `gorm:"not null"`
	WinnerCoins    uint `gorm:"not null"`
	LoserCoins     uint `gorm:"not null"`

	CreatedAt time.Time
}