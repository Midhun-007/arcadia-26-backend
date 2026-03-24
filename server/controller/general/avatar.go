package controller

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

type Avatar struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageLink   string `json:"imageLink"`
	AvatarURL   string `json:"avatarUrl"`
}

type GetAvatarsResponse struct {
	Avatars []Avatar `json:"avatars"`
}

// GetAvatars godoc
//
//	@Summary		Get all Avatars
//	@Description	Get all Avatars
//	@Tags			General
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	controller.GetAvatarsResponse	"Success"
//	@Failure		500	{object}	helper.ErrorResponse				"Internal Server Error"
//	@Router			/api/avatars [get]
func GetAvatarsGET(c *gin.Context) {
	var avatars []Avatar

	db := database.GetDB()

	log := utils.GetControllerLogger("/api/avatars [GET]")

	if err := db.Model(model.Avatar{}).Omit("created_at", "updated_at", "deleted_at").
		Where("id <= 9").Find(&avatars).Error; err != nil {
		log.Errorln(err)
		helper.SendError(c, http.StatusInternalServerError, "Unable to get avatars, Please try again later")
		return
	}

	res := GetAvatarsResponse{
		Avatars: avatars,
	}

	helper.SendResponse(c, http.StatusOK, res)
}
