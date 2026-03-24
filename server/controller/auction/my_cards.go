package controller

import (
	"net/http"
	
	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"

	"github.com/gin-gonic/gin"
)

func MyCardsGET(c *gin.Context) {
	uid := c.GetUint("userID")
	db := database.GetDB()
	log := utils.GetFunctionLogger("MyCardsGET")

	var cards []model.OwnedCard

	db.Preload("Card").
		Where("player_id = ?", uid).
		Find(&cards)

	helper.SendResponse(c, http.StatusOK, gin.H{
		"cards": cards,
	})

	log.Infof("user %d has %d owned cards", uid, len(cards))
}


