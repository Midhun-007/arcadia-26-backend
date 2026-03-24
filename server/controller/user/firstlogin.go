package controller

import (
	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
)

func ChangeFirstLoginStatus(c *gin.Context) {
	userID := c.GetUint("userID")
	db := database.GetDB()

	var user model.User
	if err := db.First(&user, userID).Error; err != nil {
		helper.SendError(c, 404, "User not found")
		return
	}

	if !user.IsFirstLogin {
		helper.SendResponse(c, 200, "Already updated")
		return
	}

	user.IsFirstLogin = false

	if err := db.Save(&user).Error; err != nil {
		helper.SendError(c, 500, "Failed to update user")
		return
	}

	helper.SendResponse(c, 200, "First login status updated")
}
