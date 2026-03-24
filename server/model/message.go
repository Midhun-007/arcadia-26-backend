package model

import (
	"time"
)

type ChatMessage struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	Username  string
	Content   string
	CreatedAt time.Time
}
