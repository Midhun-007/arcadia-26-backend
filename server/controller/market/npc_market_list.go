package controller

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	// "github.com/delta/arcadia-backend-v2/server/dto"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/helper/npc_market"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

// GetMarketInventoryGET godoc
//
//	@Summary		Get Market Inventory
//	@Description	Get available cards for the user based on their current deck
//	@Tags			Market
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	dto.MarketResponse					"Success"
//	@Failure		401	{object}	helper.ErrorResponse				"Unauthorized"
//	@Failure		500	{object}	helper.ErrorResponse				"Internal Server Error"
//	@Router			/api/market [get]
func GetMarketInventoryGET(c *gin.Context) {
	log := utils.GetControllerLogger("/api/market [GET]")

	userIDVal, exists := c.Get("userID")
	if !exists {
		log.Errorln("User ID not found in context")
		helper.SendError(c, http.StatusUnauthorized, "User not authorized 333")
		return
	}

	userID := userIDVal.(uint)
	db := database.GetDB()

	inventory, err := npc_market.GetMarketInventory(db, userID)
	if err != nil {
		log.Errorln(err)
		helper.SendError(c, http.StatusInternalServerError, "Unable to fetch market inventory")
		return
	}
	helper.SendResponse(c, http.StatusOK, inventory)
}
