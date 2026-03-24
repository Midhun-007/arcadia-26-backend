package controller

import (
	"errors"
	"net/http"
	"time"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/helper/npc_market"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var final_coins uint

func PurchaseCardPOST(c *gin.Context) {
	log := utils.GetControllerLogger("/api/market/purchase [POST]")
	db := database.GetDB()
	userIDVal, exists := c.Get("userID")
	if !exists {
		return
	}
	userID := userIDVal.(uint)

	var req dto.PurchaseCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.SendError(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {

		var state model.MarketState
		if err := tx.Where("user_id = ? AND refresh_time > ?", userID, time.Now()).First(&state).Error; err != nil {
			return errors.New("MARKET_REFRESHED")
		}
		isValid := false
		targetID := int64(req.CardID)

		checkSlice := func(ids []int64) bool {
			for _, id := range ids {
				if id == targetID {
					return true
				}
			}
			return false
		}

		if checkSlice(state.StrategyCardID) || checkSlice(state.SupportCardID) || checkSlice(state.MiniconCardID) {
			isValid = true
		}
		if !isValid {
			return errors.New("CARD_NOT_IN_ROTATION")
		}

		var card model.Card
		if err := tx.First(&card, req.CardID).Error; err != nil {
			return errors.New("CARD_NOT_FOUND")
		}

		var user model.User
		if err := tx.First(&user, userID).Error; err != nil {
			return errors.New("USER_NOT_FOUND")
		}
		unitPrice := npc_market.CalculateCardPrice(card.Rarity)
		totalPrice := unitPrice * req.Quantity

		if uint(user.Coins) < totalPrice {
			return errors.New("INSUFFICIENT_BALANCE")
		}
		var owned model.OwnedCard
		var currentQty uint = 0

		if err := tx.Where("player_id = ? AND card_id = ?", userID, req.CardID).First(&owned).Error; err == nil {
			currentQty = owned.Quantity
		}

		var limit uint = 4
		if card.Type == core.StrategyCard || card.Type == core.MiniconCard {
			limit = 2
		}

		if currentQty+req.Quantity > limit {
			return errors.New("LIMIT_EXCEEDED")
		}

		user.Coins -= totalPrice
		final_coins = user.Coins
		if err := tx.Save(&user).Error; err != nil {
			return err
		}
		if currentQty == 0 {
			newCard := model.OwnedCard{
				PlayerID: userID,
				CardID:   req.CardID,
				Quantity: req.Quantity,
			}
			if err := tx.Create(&newCard).Error; err != nil {
				return err
			}
		} else {
			owned.Quantity += req.Quantity
			if err := tx.Save(&owned).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		switch err.Error() {
		case "MARKET_REFRESHED":
			helper.SendError(c, http.StatusBadRequest, "Market has refreshed. Please reload.")
		case "CARD_NOT_IN_ROTATION":
			helper.SendError(c, http.StatusBadRequest, "This card is no longer available.")
		case "INSUFFICIENT_BALANCE":
			helper.SendError(c, http.StatusBadRequest, "Insufficient coins for purchase.")
		case "LIMIT_EXCEEDED":
			helper.SendError(c, http.StatusBadRequest, "You cannot own more of this card.")
		case "CARD_NOT_FOUND":
			helper.SendError(c, http.StatusNotFound, "Card details not found.")
		default:
			log.Errorf("Unexpected error during purchase: %v", err)
			helper.SendError(c, http.StatusInternalServerError, "Purchase failed. Please try again.")
		}
		return
	}
	helper.SendResponse(c, http.StatusOK, gin.H{"message": "Purchase successful", "coins": final_coins})
}
