package controller

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Lootbox struct {
	IsOpen    bool `json:"isOpen"` // Is the lootbox open?
	LootboxID uint `json:"lootboxID"`
}

type LootboxGETResponse struct {
	Lootboxes []Lootbox `json:"lootboxes"`
}

type LootboxOpenPOSTRequest struct {
	LootboxID uint `json:"lootboxID" form:"lootboxID" binding:"required"`
}

type LootboxOpenPOSTResponse struct {
	CoinsAwarded uint `json:"coinsawarded"`
	LootboxID    uint `json:"lootboxID"`
}

func LootboxGET(c *gin.Context) {
	userID := c.GetUint("userID")

	var lootboxes []model.GeneratedLootbox

	log := utils.GetControllerLogger("/api/lootbox [GET]")

	db := database.GetDB()

	var lootboxResponse []Lootbox

	if err := db.Where("user_id = ?", userID).Find(&lootboxes).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error fetching user lootboxes:", err)
		helper.SendError(c, http.StatusInternalServerError, "Unknown error, Try again")
		return
	}

	for _, lootbox := range lootboxes {
		lootboxResponse = append(lootboxResponse, Lootbox{
			IsOpen:    lootbox.IsOpen,
			LootboxID: lootbox.ID,
		})
	}

	var res LootboxGETResponse
	res.Lootboxes = lootboxResponse

	helper.SendResponse(c, http.StatusOK, res)
}

func LootboxOpenPOST(c *gin.Context) {
	var req LootboxOpenPOSTRequest

	userID := c.GetUint("userID")
	params := map[string]interface{}{
		"lootboxID": req.LootboxID,
		"userID":    userID,
	}
	log := utils.GetControllerLoggerWithFields("/api/lootbox/open [POST]", params)

	if err := c.Bind(&req); err != nil {
		log.WithContext(c.Request.Context()).Debug("Binding Error:", err)
		helper.SendError(c, http.StatusBadRequest, "Bad request")
		return
	}

	var lootbox model.GeneratedLootbox
	var user model.User

	db := database.GetDB()
	tx := db.Begin()

	if err := tx.Preload("Lootbox").First(&lootbox, "lootbox_id = ? AND user_id = ?", req.LootboxID, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.WithContext(c.Request.Context()).Error("Lootbox not found for user")
			tx.Rollback()
			helper.SendError(c, http.StatusNotFound, "Could not find lootboxes, Try again")
			return
		}
		log.WithContext(c.Request.Context()).Error("Error finding lootbox:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Unknown error, Try again")
		return
	}

	if lootbox.IsOpen {
		log.WithContext(c.Request.Context()).Debug("Attempted to open already opened lootbox")
		tx.Rollback()
		helper.SendError(c, http.StatusConflict, "Lootbox already opened!")
		return
	}

	lootbox.IsOpen = true

	if err := tx.First(&user, "id = ?", userID).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error fetching user for lootbox:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Unknown error, try again?")
		return
	}

	newCoins := user.Coins + lootbox.Lootbox.Coins

	if err := tx.Save(&lootbox).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error saving opened lootbox:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Unknown error, Try again")
		return
	}

	if err := tx.Model(&user).Update("coins", newCoins).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error updating user coins:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Unknown error, Try again")
		return
	}

	if err := tx.Commit().Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error committing lootbox transaction:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Unknown error, Try again")
		return
	}

	helper.SendResponse(c, http.StatusOK, LootboxOpenPOSTResponse{
		CoinsAwarded: lootbox.Lootbox.Coins,
		LootboxID:    req.LootboxID,
	})
}
