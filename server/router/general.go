package router

import (
	controller "github.com/delta/arcadia-backend-v2/server/controller/general"

	"github.com/delta/arcadia-backend-v2/server/middleware"
	"github.com/gin-gonic/gin"
)

func generalRouter(superRoute *gin.RouterGroup) {
	superRoute.GET("/leaderboard", controller.GetLeaderboard)
	superRoute.Use(middleware.Auth)
	superRoute.Use(middleware.UserRateLimiter())
	{
		superRoute.GET("/avatars", controller.GetAvatarsGET)
		superRoute.GET("/regions", controller.GetRegionsGET)
		superRoute.GET("/profile", controller.GetUserByIDGET)
		superRoute.GET("/lootbox", controller.LootboxGET)
		superRoute.POST("/lootbox/open", controller.LootboxOpenPOST)

	}
}
