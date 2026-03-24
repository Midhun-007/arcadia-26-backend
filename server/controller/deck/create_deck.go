package controller

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
)

type CreateDeckCardInput struct {
	ID uint `json:"id"`
}

type CreateDeckRequest struct {
	Cards    []CreateDeckCardInput `json:"cards"`
	DeckName string                `json:"deckName"`
}

func CreateDeck(c *gin.Context) {

	userID, exists := c.Get("userID")
	if !exists {
		helper.SendError(c, 400, "User ID not found in context")
		return
	}
	db := database.GetDB()

	var req CreateDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.SendError(c, 400, "Invalid request body")
		return
	}
	var deckNameRegex = regexp.MustCompile(`^[a-zA-Z]{3,30}$`)
	if !deckNameRegex.MatchString(req.DeckName) {
		helper.SendError(c, 400, "Deck name must be 3-30 characters long and can only contain letters")
		return
	}
	if req.DeckName == "" {
		helper.SendError(c, 400, "Deck name is required")
		return
	}

	if len(req.Cards) == 0 {
		helper.SendError(c, 400, "Deck cannot be empty")
		return
	}
	if len(req.Cards) < int(core.MaxDeckSize)	|| len(req.Cards) > int(core.MaxDeckSize)	{
		helper.SendError(c, 400, fmt.Sprintf("Deck must contain exactly %d cards", core.MaxDeckSize))
		return
	}
	tx := db.Begin()
	if tx.Error != nil {
		helper.SendError(c, 500, "Failed to start database transaction")
		return
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	/* -------- BUILD CARD MAP -------- */
	type cardInfo struct {
		Quantity uint
	}

	cardMap := make(map[uint]*cardInfo)

	for _, card := range req.Cards {
		if card.ID == 0 {
			tx.Rollback()
			helper.SendError(c, http.StatusBadRequest, "Invalid card ID")
			return
		}
		if _, ok := cardMap[card.ID]; !ok {
			cardMap[card.ID] = &cardInfo{
				Quantity: 1,
			}
		} else {
			cardMap[card.ID].Quantity++
		}
	}

	/*----deck limit check----*/
	var existingDeckCount int64
	if err := tx.Model(&model.Deck{}).
		Where("player_id = ?", userID).
		Count(&existingDeckCount).Error; err != nil {
		tx.Rollback()
		helper.SendError(c, 500, "Database error checking existing decks")
		return
	}

	if existingDeckCount >= int64(core.DeckLimit) {
		tx.Rollback()
		helper.SendError(c, 400, "Deck limit reached")
		return
	}
	/* -------- OWNERSHIP CHECK -------- */
	cardIDs := make([]uint, 0, len(cardMap))
	for cardID := range cardMap {
		cardIDs = append(cardIDs, cardID)
	}

	var ownedCards []model.OwnedCard

	err := tx.
		Where("player_id = ? AND card_id IN ?", userID, cardIDs).
		Find(&ownedCards).Error

	if err != nil {
		tx.Rollback()
		helper.SendError(c, 500, "Database error checking owned cards")
		return
	}

	// Build owned map: cardID -> owned quantity
	ownedMap := make(map[uint]uint)
	for _, oc := range ownedCards {
		ownedMap[oc.CardID] = oc.Quantity
	}

	// Validate required vs owned quantity
	for cardID, info := range cardMap {
		ownedQty, ok := ownedMap[cardID]

		if !ok {
			tx.Rollback()
			helper.SendError(c, 400, "Cannot create deck with unowned cards")
			return
		}

		if ownedQty < info.Quantity {
			tx.Rollback()
			helper.SendError(
				c,
				400,
				fmt.Sprintf("Not enough copies of card ID %d", cardID),
			)
			return
		}
	}

	/* -------- CREATE DECK -------- */
	deck := model.Deck{
		PlayerID: userID.(uint),
		DeckName: req.DeckName,
	}

	if err := tx.Create(&deck).Error; err != nil {
		tx.Rollback()
		helper.SendError(c, 500, "Failed to create deck")
		return
	}

	/* -------- CREATE DECK CARDS -------- */
	for cardID, info := range cardMap {
		var card model.Card
		if err := tx.First(&card, cardID).Error; err != nil {
			tx.Rollback()
			helper.SendError(c, 400, "Invalid card ID")
			return
		}

		deckCard := model.DeckCard{
			DeckID:   deck.ID,
			CardID:   cardID,
			Card:     card,
			Quantity: info.Quantity,
		}

		if err := tx.Create(&deckCard).Error; err != nil {
			tx.Rollback()
			helper.SendError(c, 400, err.Error())
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		helper.SendError(c, 500, "Failed to save deck")
		return
	}

	helper.SendResponse(c, 200, gin.H{
		"deckId":   deck.ID,
		"deckName": deck.DeckName,
		"status":   "deck created",
	})
}
