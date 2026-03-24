package controller

import (
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"net/http"
	"strings"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	deckHelper "github.com/delta/arcadia-backend-v2/server/helper/deck"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GenerateReferralCode(username string) string {
	hash := sha256.Sum256([]byte(username))
	return hex.EncodeToString(hash[:])[:20] // Convert to hex and truncate to 20 characters
}

type SignUpRequest struct {
	Username string `json:"username" form:"username" binding:"required"`
	College  string `json:"college" form:"college" binding:"required"`
	Contact  string `json:"contact" form:"contact" binding:"required"`
}

const defaultXP = 0

func SignUpUserPOST(c *gin.Context) {
	var req SignUpRequest

	id := c.GetUint("userID")
	params := map[string]interface{}{
		"userID": id,
	}
	log := utils.GetControllerLoggerWithFields("/api/user/signup/complete [POST]", params)

	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithContext(c.Request.Context()).Debug("Error in binding JSON:", err)
		helper.SendError(c, http.StatusBadRequest, "Error")
		return
	}

	db := database.GetDB()
	tx := db.Begin()

	var userDetails model.User
	var usernameAlreadyTaken = true
	if err := db.Where("username = ?", req.Username).First(&userDetails).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			usernameAlreadyTaken = false
		} else {
			log.WithContext(c.Request.Context()).Error("Error in Fetching User:", err)
			tx.Rollback()
			helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
			return
		}
	}

	if usernameAlreadyTaken {
		tx.Rollback()
		helper.SendError(c, http.StatusBadRequest, "Username already taken. Please choose another username.")
		return
	}

	if err := tx.First(&userDetails, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.WithContext(c.Request.Context()).Info("User not registered before signup")
			helper.SendError(c, http.StatusBadRequest, "User has not Registered")
		} else {
			log.WithContext(c.Request.Context()).Error("Error in Fetching UserReg:", err)
			helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
		}
		tx.Rollback()
		return
	}

	if userDetails.FormFilled {
		tx.Rollback()
		helper.SendError(c, http.StatusBadRequest, "User has already Filled the Form")
		return
	}

	userDetails.Username = req.Username
	userDetails.College = req.College
	userDetails.Contact = req.Contact
	userDetails.FormFilled = true
	if strings.HasPrefix(strings.ToUpper(userDetails.Username), "DM") {
		log.WithContext(c.Request.Context()).Info("Invalid DM username attempt")
		tx.Rollback()
		helper.SendError(c, http.StatusBadRequest, "Username cannot start with 'DM'")
		return
	}
	if err := tx.Save(&userDetails).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error in Saving UserReg:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
		return
	}

	userDetails.Trophies = core.DefaultTrophies
	userDetails.XP = defaultXP
	userDetails.AvatarID = 1
	userDetails.ReferralCode = GenerateReferralCode(userDetails.Username)

	selectedDeck := core.StarterDecks[rand.Intn(len(core.StarterDecks))]

	deckID, err := deckHelper.CreateDeck(tx, userDetails.ID, selectedDeck)
	if err != nil {
		log.WithContext(c.Request.Context()).Error("Error Creating Deck Cards : ", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Error in Creating Deck Cards")
		return
	}
	userDetails.CurrentDeckID = deckID

	if err := tx.Save(&userDetails).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error Updating User : ", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
		return
	}

	var defaultLootboxes []model.Lootbox
	if err := tx.Find(&defaultLootboxes).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error In Finding LootBoxes : ", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
		return
	}

	if len(defaultLootboxes) == 0 {
		log.WithContext(c.Request.Context()).Error("No default lootboxes found")
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
		return
	}

	var generatedLootboxes []model.GeneratedLootbox
	for _, lootbox := range defaultLootboxes {
		generatedLootbox := model.GeneratedLootbox{
			UserID:    userDetails.ID,
			LootboxID: lootbox.ID,
		}
		generatedLootboxes = append(generatedLootboxes, generatedLootbox)
	}

	if err := tx.Create(&generatedLootboxes).Error; err != nil {
		log.WithContext(c.Request.Context()).Error("Error creating generated lootboxes:", err)
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Error in Signing Up User")
		return
	}
	tx.Commit()

	helper.SendResponse(c, http.StatusOK, "All Ready! Login to Begin")
}
