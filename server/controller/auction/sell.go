package controller

import (
	"fmt"
	"net/http"
	"time"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

type SellMiniconReq struct {
	CardID     uint  `json:"cardID" binding:"required"`
	BasePrice  uint  `json:"basePrice" binding:"required"`
	DurationHr int64 `json:"durationHr" binding:"required"`
	ForceSell  bool  `json:"forceSell"`
}

func SellMiniconPOST(c *gin.Context) {
	log := utils.GetFunctionLogger("SellMiniconPOST")
	userID := c.GetUint("userID")
	db := database.GetDB()

	var req SellMiniconReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.SendResponse(c, http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var ownedCard model.OwnedCard
	if err := db.
		Preload("Card").
		Preload("Player").
		Where("player_id = ? AND card_id = ?", userID, req.CardID).
		First(&ownedCard).Error; err != nil {

		helper.SendResponse(c, http.StatusForbidden, gin.H{
			"error": "you do not own this card",
		})
		return
	}

	if ownedCard.Quantity == 0 {
		helper.SendResponse(c, http.StatusForbidden, gin.H{
			"error": "cannot sell this card",
		})
		return
	}

	var deckUsageCount int64
	db.Model(&model.DeckCard{}).
		Joins("JOIN decks ON decks.id = deck_cards.deck_id").
		Where("decks.player_id = ? AND deck_cards.card_id = ?", userID, ownedCard.CardID).
		Count(&deckUsageCount)

	if deckUsageCount > 0 && !req.ForceSell {
		helper.SendResponse(c, http.StatusBadRequest, gin.H{
			"warning":           "card is currently used in a deck",
			"forceSellRequired": true,
		})
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {

		if deckUsageCount > 0 && req.ForceSell {

			subQuery := tx.
				Model(&model.Deck{}).
				Select("id").
				Where("player_id = ?", userID)

			if err := tx.
				Where("card_id = ?", ownedCard.CardID).
				Where("deck_id IN (?)", subQuery).
				Delete(&model.DeckCard{}).Error; err != nil {
				return err
			}
		}

		if ownedCard.Quantity <= 1 {
			if err := tx.Delete(&ownedCard).Error; err != nil {
				return err
			}
		} else {
			ownedCard.Quantity--
			if err := tx.Save(&ownedCard).Error; err != nil {
				return err
			}
		}

		auction := model.Auction{
			SellerID:     userID,
			OwnedCardID:  ownedCard.ID,
			BasePrice:    req.BasePrice,
			CurrentPrice: req.BasePrice,
			Status:       model.Ongoing,
			ExpiryTime:   time.Now().Add(time.Hour * time.Duration(req.DurationHr)).Unix(),
		}

		if err := tx.Create(&auction).Error; err != nil {
			return err
		}

		helper.SendResponse(c, http.StatusOK, gin.H{
			"auction": auction,
			"card":    ownedCard.Card,
			"player":  ownedCard.Player,
		})
		return nil
	})

	if err != nil {
		log.Errorf("sell failed: %v", err)
		fmt.Println("Error selling card:", err)
		helper.SendResponse(c, http.StatusInternalServerError, gin.H{
			"error": "failed to sell card",
		})
	}
}
