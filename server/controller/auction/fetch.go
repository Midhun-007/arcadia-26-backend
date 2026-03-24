package controller

import (
	"net/http"
	"time"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func OngoingAuctionGET(c *gin.Context) {
	db := database.GetDB()
	uid := c.GetUint("userID")

	var a []model.Auction

	db.
		Preload("OwnedCard", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("OwnedCard.Card").
		Where("status = ? AND expiry_time > ?", model.Ongoing, time.Now().Unix()).
		Where("seller_id != ?", uid).
		Find(&a)

	helper.SendResponse(c, http.StatusOK, gin.H{
		"auctions": a,
	})
}

func CardCurrentlySellingGET(c *gin.Context) {
	uid := c.GetUint("userID")
	db := database.GetDB()

	var a []model.Auction

	db.
		Where("seller_id = ? AND status = ?", uid, model.Ongoing).
		Preload("OwnedCard", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("OwnedCard.Card").
		Find(&a)

	helper.SendResponse(c, http.StatusOK, gin.H{
		"auctions": a,
	})
}

func CurrentBiddingCardsGET(c *gin.Context) {
	uid := c.GetUint("userID")
	db := database.GetDB()

	var a []model.Auction

	db.Where("current_buyer_id = ? AND status = ?", uid, model.Ongoing).
		Preload("OwnedCard", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("OwnedCard.Card").
		Find(&a)

	helper.SendResponse(c, http.StatusOK, gin.H{
		"auctions": a,
	})
}

func CardPreviouslySoldGET(c *gin.Context) {
	uid := c.GetUint("userID")
	db := database.GetDB()

	var a []model.Auction

	db.Where("seller_id = ? AND status = ?", uid, model.Sold).
		Preload("OwnedCard", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("OwnedCard.Card").
		Preload("OwnedCard.Player").
		Preload("OwnedCard.Player.Avatar").
		Find(&a)

	helper.SendResponse(c, http.StatusOK, gin.H{
		"auctions": a,
	})
}

func AuctionHistoryCardsGET(c *gin.Context) {
	uid := c.GetUint("userID")
	db := database.GetDB()

	var auctions []model.Auction

	db.
		Where("seller_id = ? OR current_buyer_id = ?", uid, uid).
		Order("created_at DESC").
		Preload("OwnedCard", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("OwnedCard.Card").
		Preload("OwnedCard.Player").
		Preload("OwnedCard.Player.Avatar").
		Find(&auctions)

	helper.SendResponse(c, http.StatusOK, gin.H{
		"auctions": auctions,
	})
}