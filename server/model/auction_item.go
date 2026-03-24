package model

import (
	"gorm.io/gorm"
)

type AuctionStatus string

const (
	Ongoing   AuctionStatus = "ongoing"
	Sold      AuctionStatus = "sold"
	Expired   AuctionStatus = "expired"
)

type Auction struct {
	gorm.Model

	SellerID    uint `gorm:"not null"`

	OwnedCardID uint      `gorm:"not null;index"`
	OwnedCard   OwnedCard `gorm:"constraint:OnDelete:CASCADE;foreignKey:OwnedCardID;references:ID"`

	BasePrice      uint          `gorm:"not null"`
	CurrentPrice   uint
	CurrentBuyerID uint
	Status         AuctionStatus `gorm:"not null"`
	ExpiryTime     int64         `gorm:"not null"`
}