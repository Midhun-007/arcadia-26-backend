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

type GetReferralCodeResponse struct {
	ReferralCode string `json:"referralCode"`
}

// GetReferralCode godoc
//
//	@Summary		Get user referral code
//	@Description	Gets the referral code for the user.
//	@Tags			User
//	@Produce		json
//	@Success		200	{object}	GetReferralCodeResponse	"Success"
//	@Failure		401	{object}	helper.ErrorResponse	"Unauthorized"
//	@Failure		403	{object}	helper.ErrorResponse	"User not found"
//	@Failure		500	{object}	helper.ErrorResponse	"Internal Server Error"
//	@Router			/user/referral [GET]
//	@Security		ApiKeyAuth
func GetReferralCodeGET(c *gin.Context) {
	userID := c.GetUint("userID")

	db := database.GetDB()

	var user model.User

	log := utils.GetControllerLogger("/user/referral [GET]")

	if err := db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Error("User not found:", err)
			helper.SendError(c, http.StatusForbidden, "User not found")
			return
		} else {
			log.Error("Error in getting user:", err)
			helper.SendError(c, http.StatusInternalServerError, "Error in getting user")
			return
		}
	}

	referralCode := user.ReferralCode

	if referralCode == "" {
		log.Error("Referral code is empty for user:", userID)
		helper.SendError(c, http.StatusInternalServerError, "Referral code not generated")
		return
	}

	res := GetReferralCodeResponse{
		ReferralCode: referralCode,
	}

	helper.SendResponse(c, http.StatusOK, res)
}
