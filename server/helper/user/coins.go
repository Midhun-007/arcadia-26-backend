package user

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

func GetUserCoins(c *gin.Context) uint {
	db := database.GetDB()
	userID := c.GetUint("userID")
	log := utils.GetFunctionLogger("GetUserCoins")
	type UserCoins struct {
		Coins uint `json:"coins"`
	}
	var UserCoinInfo UserCoins
	if err := db.Model(model.User{}).
		Select("users.coins as coins").
		Where("users.id = ? ", userID).
		Find(&UserCoinInfo).Error; err != nil {
		log.Errorln("Error in retrieving users's coin info - User id : ", userID, "Error:", err)
		helper.SendError(c, http.StatusBadRequest, "Error in retrieving users's coin info")
		return 0
	}
	return UserCoinInfo.Coins
}
