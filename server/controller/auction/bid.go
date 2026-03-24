package controller

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
)

type AddBidReq struct {
	AuctionID uint `json:"auctionID" binding:"required"`
	BidAmount uint `json:"bidAmount" binding:"required"`
}

func AddBidPATCH(c *gin.Context) {
	userID := c.GetUint("userID")
	db := database.GetDB()
	log := utils.GetFunctionLogger("AddBidPATCH")

	var req AddBidReq
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Errorf("invalid request: %v", err)
		helper.SendError(c, http.StatusBadRequest, "invalid request parameters")
		return
	}

	var auction model.Auction

	err := db.Transaction(func(tx *gorm.DB) error {

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&auction, req.AuctionID).Error; err != nil {
			helper.SendError(c, http.StatusNotFound, "auction not found")
			return err
		}

		if auction.Status != model.Ongoing || auction.ExpiryTime < time.Now().Unix() {
			helper.SendError(c, http.StatusForbidden, "auction is not active")
			return errors.New("auction is not active")
		}

		if auction.SellerID == userID {
			helper.SendError(c, http.StatusForbidden, "cannot bid on your own auction")
			return errors.New("cannot bid on your own auction")
		}

		if req.BidAmount <= auction.CurrentPrice {
			helper.SendError(c, http.StatusBadRequest, "bid amount is not higher than current price")
			return errors.New("bid amount is not higher than current price")
		}

		var bidder model.User
		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&bidder, userID).Error; err != nil {
			helper.SendError(c, http.StatusNotFound, "user not found")
			return err
		}

		if bidder.Coins < req.BidAmount {
			helper.SendError(c, http.StatusBadRequest, "insufficient coins")
			return errors.New("insufficient coins")
		}

		if auction.CurrentBuyerID != 0 {
			var prev model.User
			if err := tx.
				Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&prev, auction.CurrentBuyerID).Error; err == nil {

				prev.Coins += auction.CurrentPrice
				if err := tx.Save(&prev).Error; err != nil {
					log.Errorf("error saving previous bidder: %v", err)
					return err
				}
			}
		}

		bidder.Coins -= req.BidAmount
		if err := tx.Save(&bidder).Error; err != nil {
			log.Errorf("error saving bidder: %v", err)
			return err
		}

		auction.CurrentPrice = req.BidAmount
		auction.CurrentBuyerID = userID

		return tx.Save(&auction).Error
	})

	if err != nil {
		log.Errorf("failed to add bid: %v", err)
		helper.SendError(c, http.StatusInternalServerError, "failed to add bid")
		return
	}

	var fullAuction model.Auction
	if err := db.
		Preload("OwnedCard").
		Preload("OwnedCard.Card").
		First(&fullAuction, auction.ID).Error; err != nil {

		log.Errorf("failed to preload auction: %v", err)
		helper.SendError(c, http.StatusInternalServerError, "failed to fetch auction details")
		return
	}

	helper.SendResponse(c, http.StatusOK, gin.H{
		"auction": fullAuction,
	})

	log.Infof("bid added successfully: auctionID=%d", fullAuction.ID)
}