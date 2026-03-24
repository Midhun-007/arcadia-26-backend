package controller

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

type Region struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	CatchPhrase   string `json:"catch_phrase"`
	TravelMessage string `json:"travel_message"`
}

type GetRegionsResponse struct {
	Regions []Region `json:"regions"`
}

// Get Regions godoc
//
//	@Summary		Get all Regions
//	@Description	Get all Regions
//	@Tags			General
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	controller.GetRegionsResponse	"Success"
//	@Failure		500	{object}	helper.ErrorResponse				"Internal Server Error"
//	@Router			/api/regions [get]
func GetRegionsGET(c *gin.Context) {
	var regions []Region

	db := database.GetDB()

	log := utils.GetControllerLogger("/api/regions [GET]")

	if err := db.Model(model.Region{}).Omit("created_at", "updated_at", "deleted_at").
		Find(&regions).Error; err != nil {
		log.Errorln(err)
		helper.SendError(c, http.StatusInternalServerError, "Unable to get regions, Please try again later")
		return
	}

	res := GetRegionsResponse{
		Regions: regions,
	}

	helper.SendResponse(c, http.StatusOK, res)
}
