package controller

import (
	"fmt"
	"strconv"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
)

type DeckNameResponse struct {
	DeckID   uint   `json:"deckID"`
	DeckName string `json:"deckName"`
}
type UpdateDeckCardInput struct {
	ID uint `json:"id"`
}

type UpdateDeckRequest struct {
	DeckID uint                  `json:"deckId"`
	Cards  []UpdateDeckCardInput `json:"cards"`
}

func NumberOfDecks(c *gin.Context) {
	db := database.GetDB()

	userID, exists := c.Get("userID")
	if !exists {
		helper.SendError(c, 401, "Unauthorized")
		return
	}

	var deckCount int64
	if err := db.
		Model(&model.Deck{}).
		Where("player_id = ?", userID).
		Count(&deckCount).Error; err != nil {

		helper.SendError(c, 500, "Error counting decks")
		return
	}

	helper.SendResponse(c, 200, gin.H{
		"deckCount": deckCount,
	})
}

func GetDeckNames(c *gin.Context) {
	db := database.GetDB()
	userID, exists := c.Get("userID")
	if !exists {
		helper.SendError(c, 400, "User ID not found in context")
		return
	}

	var decks []model.Deck
	if err := db.Where("player_id = ?", userID).Find(&decks).Error; err != nil {
		c.JSON(500, gin.H{"error": "Error fetching decks"})
		return
	}

	var response []DeckNameResponse
	for _, deck := range decks {
		response = append(response, DeckNameResponse{
			DeckID:   deck.ID,
			DeckName: deck.DeckName,
		})
	}

	helper.SendResponse(c, 200, response)
}
func GetDeckCards(c *gin.Context) {
	db := database.GetDB()

	userID := c.GetUint("userID")
	deckIDParam := c.Param("deckId")

	deckID, err := strconv.ParseUint(deckIDParam, 10, 64)
	if err != nil {
		helper.SendError(c, 400, "Invalid deck ID")
		return
	}

	/* ---------- VERIFY DECK OWNERSHIP ---------- */
	var deck model.Deck
	if err := db.Where("id = ? AND player_id = ?", deckID, userID).First(&deck).Error; err != nil {
		helper.SendError(c, 404, "Deck not found")
		return
	}

	/* ---------- FETCH DECK CARDS ---------- */
	var deckCards []model.DeckCard
	if err := db.Where("deck_id = ?", deckID).Find(&deckCards).Error; err != nil {
		helper.SendError(c, 500, "Failed to fetch deck cards")
		return
	}

	/* ---------- BUILD RESPONSE ---------- */
	var responseList []GetOwnedCardsResponse

	for _, deckCard := range deckCards {
		cardDTO, err := getCard(deckCard.CardID, db)
		if err != nil {
			helper.SendError(c, 500, "Error fetching card details")
			return
		}

		cardResponse := GetOwnedCardsResponseFromCard(cardDTO)

		// IMPORTANT: expand by quantity
		for i := 0; i < int(deckCard.Quantity); i++ {
			responseList = append(responseList, cardResponse)
		}
	}

	c.JSON(200, gin.H{
		"deckId":   deck.ID,
		"deckName": deck.DeckName,
		"cards":    responseList,
	})
}
func UpdateDeck(c *gin.Context) {
	db := database.GetDB()

	userID, exists := c.Get("userID")
	if !exists {
		helper.SendError(c, 401, "Unauthorized")
		return
	}

	var req UpdateDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.SendError(c, 400, "Invalid request body")
		return
	}

	if req.DeckID == 0 || len(req.Cards) == 0 {
		helper.SendError(c, 400, "Invalid deck update request")
		return
	}
	if len(req.Cards) < int(core.MaxDeckSize)	|| len(req.Cards) > int(core.MaxDeckSize)	{
		helper.SendError(c, 400, fmt.Sprintf("Deck must contain exactly %d cards", core.MaxDeckSize))
		return
	}

	tx := db.Begin()
	if tx.Error != nil {
		helper.SendError(c, 500, "Database unavailable")
		return
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var deck model.Deck
	if err := tx.
		Where("id = ? AND player_id = ?", req.DeckID, userID).
		First(&deck).Error; err != nil {

		tx.Rollback()
		helper.SendError(c, 404, "Deck not found")
		return
	}

	// Build card map
	cardMap := make(map[uint]uint)
	for _, card := range req.Cards {
		if card.ID == 0 {
			tx.Rollback()
			helper.SendError(c, 400, "Invalid card ID")
			return
		}
		cardMap[card.ID]++
	}

	cardIDs := make([]uint, 0, len(cardMap))
	for id := range cardMap {
		cardIDs = append(cardIDs, id)
	}

	/* -------- OWNERSHIP + QUANTITY CHECK -------- */
	var ownedCards []model.OwnedCard

	if err := tx.
		Where("player_id = ? AND card_id IN ?", userID, cardIDs).
		Find(&ownedCards).Error; err != nil {

		tx.Rollback()
		helper.SendError(c, 500, "Ownership check failed")
		return
	}

	// Build owned map: cardID -> owned quantity
	ownedMap := make(map[uint]uint)
	for _, oc := range ownedCards {
		ownedMap[oc.CardID] = oc.Quantity
	}

	// Validate required vs owned quantity
	for cardID, requiredQty := range cardMap {
		ownedQty, ok := ownedMap[cardID]

		if !ok {
			tx.Rollback()
			helper.SendError(c, 400, "Unowned cards detected")
			return
		}

		if ownedQty < requiredQty {
			tx.Rollback()
			helper.SendError(
				c,
				400,
				fmt.Sprintf("Not enough copies of card ID %d", cardID),
			)
			return
		}
	}

	if err := tx.
		Unscoped().
		Where("deck_id = ?", deck.ID).
		Delete(&model.DeckCard{}).Error; err != nil {

		tx.Rollback()
		helper.SendError(c, 500, "Failed to clear deck")
		return
	}

	for cardID, qty := range cardMap {
		if err := tx.Create(&model.DeckCard{
			DeckID:   deck.ID,
			CardID:   cardID,
			Quantity: qty,
		}).Error; err != nil {

			tx.Rollback()
			helper.SendError(c, 500, "Failed to update deck")
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		helper.SendError(c, 500, "Failed to save deck")
		return
	}

	helper.SendResponse(c, 200, gin.H{
		"deckId": deck.ID,
		"status": "deck updated",
	})
}
