package controller

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

type ConstantsResponse struct {
	Name  model.ConstantType `json:"name"`
	Value int                `json:"value"`
}

// GetConstants godoc
//
//	@Summary		Get all Constants
//	@Description	Get all Constants
//	@Tags			Admin
//	@Produce		json
//	@Success		200	{object}	[]ConstantsResponse
//	@Failure		400	{object}	helper.ErrorResponse
//	@Router			/api/admin/constants [get]
//
//	@Security		ApiKeyAuth
func GetConstantsGET(c *gin.Context) {
	var log = utils.GetControllerLogger("api/constants [GET]")
	db := database.GetDB()

	var response []ConstantsResponse

	if err :=  db.Model(&model.Constant{}).
		Select("name, value").
		Find(&response).
		Error; err != nil {
		log.Error("Unable to fetch constants. Error: ", err)
		// !! Note: only send the err.Error() response for admin routes
		helper.SendError(c, http.StatusBadRequest, "Unable to fetch constants. Error: "+err.Error())
		return
	}

	helper.SendResponse(c, http.StatusOK, response)
}
