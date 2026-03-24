package controller

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	dto "github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GetOwnedCardsResponse struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	ImageURL      string `json:"imageUrl"`
	Rarity        string `json:"rarity"`
	Type          string `json:"type"`
	Quantity      uint   `json:"quantity"`
	Minicon       bool   `json:"minicon"`
	MiniconHealth int    `json:"miniconHealth"`

	BasicAttack     string `json:"basicAttack"`
	BasicAttackType string `json:"basicAttackType"`
	BasicAttackText string `json:"basicAttackText"`
	BasicAttackCost int    `json:"basicAttackCost"`

	PassiveAttack     string `json:"passiveAttack"`
	PassiveAttackType string `json:"passiveAttackType"`
	PassiveAttackText string `json:"passiveAttackText"`
	PassiveAttackCost int    `json:"passiveAttackCost"`

	AdvancedAttack     string `json:"advancedAttack"`
	AdvancedAttackType string `json:"advancedAttackType"`
	AdvancedAttackText string `json:"advancedAttackText"`
	AdvancedAttackCost int    `json:"advancedAttackCost"`

	EliteAttack     string `json:"eliteAttack"`
	EliteAttackType string `json:"eliteAttackType"`
	EliteAttackText string `json:"eliteAttackText"`
	EliteAttackCost int    `json:"eliteAttackCost"`
}

// router function
func GetOwnedCardsResponseListFromCards(c *gin.Context) {

	userID, exists := c.Get("userID")
	if !exists {
		helper.SendError(c, 400, "User ID not found in context")
		return
	}
	db := database.GetDB()
	var ownedCards []model.OwnedCard
	if err := db.Where("player_id = ?", userID).Find(&ownedCards).Error; err != nil {
		helper.SendError(c, 500, "Error in fetching owned cards")
		return
	}

	responseList := make([]GetOwnedCardsResponse, 0, len(ownedCards))
	for _, ownedCard := range ownedCards {
		cardDTO, err := getCard(ownedCard.CardID, db)
		if err != nil {
			helper.SendError(c, 500, "Error in fetching card details")
			return
		}
		cardResponse := GetOwnedCardsResponseFromCard(cardDTO)
		cardResponse.Quantity = ownedCard.Quantity
		responseList = append(responseList, cardResponse)
	}

	c.JSON(200, gin.H{
		"ownedCards": responseList,
	})
}

//-----------------
// -----Helpers------
// ---------------------

func getCard(cardID uint, tx *gorm.DB) (dto.CardDTO, error) {
	var dbCard model.Card

	if err := tx.First(&dbCard, cardID).Error; err != nil {
		return dto.CardDTO{}, err
	}

	if dbCard.Type != core.MiniconCard {
		return dto.ToCardDTO(dbCard, nil), nil
	}

	miniconCard, err := begin.GetMinicon(tx, dbCard)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {

			return dto.ToCardDTO(dbCard, nil), nil
		}
		return dto.CardDTO{}, err
	}

	miniconDTO := dto.ToMiniconDTO(miniconCard)
	return dto.ToCardDTO(dbCard, &miniconDTO), nil
}

func GetOwnedCardsResponseFromCard(card dto.CardDTO) GetOwnedCardsResponse {
	resp := GetOwnedCardsResponse{
		ID:          card.ID,
		Name:        card.Name,
		Description: card.Description,
		ImageURL:    card.ImageLink,
		Rarity:      string(card.Rarity),
		Type:        string(card.Type),
		Minicon:     false, // default

	}

	// Not a minicon → empty fields are fine
	if card.Minicon == nil {
		return resp
	}

	resp.Minicon = true
	resp.MiniconHealth = int(card.Minicon.Health)

	for _, ability := range card.Minicon.Abilities {
		switch ability.Type {

		case core.BasicAttack:
			resp.BasicAttack = ability.Name
			resp.BasicAttackType = string(ability.Type)
			resp.BasicAttackText = ability.Text
			resp.BasicAttackCost = int(ability.Cost)

		case core.PassiveAbility:
			resp.PassiveAttack = ability.Name
			resp.PassiveAttackType = string(ability.Type)
			resp.PassiveAttackText = ability.Text
			resp.PassiveAttackCost = int(ability.Cost)

		case core.AdvancedAttack:
			resp.AdvancedAttack = ability.Name
			resp.AdvancedAttackType = string(ability.Type)
			resp.AdvancedAttackText = ability.Text
			resp.AdvancedAttackCost = int(ability.Cost)

		case core.EliteAttack:
			resp.EliteAttack = ability.Name
			resp.EliteAttackType = string(ability.Type)
			resp.EliteAttackText = ability.Text
			resp.EliteAttackCost = int(ability.Cost)
		}
	}

	return resp
}
