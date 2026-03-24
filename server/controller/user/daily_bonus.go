package controller

import (
	"log"
	"net/http"
	"time"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

type DailyBonus struct {
	UpdatedCoins    uint `json:"updatedCoins"`
	DailyBonusCoins uint `json:"dailyBonusCoins"`
}

func DailyBonusPOST(c *gin.Context) {
	userID := c.GetUint("userID")

	db := database.GetDB()
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var user model.User

	if err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		tx.Rollback()
		helper.SendError(c, http.StatusBadRequest, "User Not Found")
		return
	}

	today := time.Now().Format("2006-01-02")
	var bonus uint = 0

	if user.LastLogin != today {
		log.Println("Eligible for daily bonus")
		bonus = helper.DailyBonusUpdater(tx, &user)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		helper.SendError(c, http.StatusInternalServerError, "Transaction failed")
		return
	}

	res := DailyBonus{
		UpdatedCoins:    user.Coins,
		DailyBonusCoins: bonus,
	}

	helper.SendResponse(c, http.StatusOK, res)
}
