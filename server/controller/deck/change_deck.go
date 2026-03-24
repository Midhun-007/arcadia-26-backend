package controller

import (
	"strconv"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
)

func toUint(s string) uint {
	v, _ := strconv.ParseUint(s, 10, 32)
	return uint(v)
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func DefaultDeck(c *gin.Context) {
	deckID := c.Param("deckId")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(400, ErrorResponse{Error: "User ID not found in context"})
		return
	}

	db := database.GetDB()
	var deck model.Deck
	if err := db.Where("id = ? AND player_id = ?", toUint(deckID), userID).First(&deck).Error; err != nil {
		c.JSON(404, ErrorResponse{Error: "Deck not found"})
		return
	}
	var user model.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(404, ErrorResponse{Error: "User not found"})
		return
	}

	user.CurrentDeckID = deck.ID
	if err := db.Save(&user).Error; err != nil {
		c.JSON(500, ErrorResponse{Error: "Failed to update user's current deck"})
		return
	}

	c.JSON(200, gin.H{"message": "Default deck updated successfully"})

}
