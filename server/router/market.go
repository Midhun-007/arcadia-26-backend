package router

import (
	controller "github.com/delta/arcadia-backend-v2/server/controller/market"
	"github.com/delta/arcadia-backend-v2/server/middleware"

	"github.com/gin-gonic/gin"
)

func marketRoutes(superRoute *gin.RouterGroup) {
	marketRoutes := superRoute.Group("/market")
	marketRoutes.Use(middleware.Auth)
	marketRoutes.Use(middleware.UserRateLimiter())
	{
		marketRoutes.GET("/npc", controller.GetMarketInventoryGET)
		marketRoutes.POST("/purchase", controller.PurchaseCardPOST)
	}
}
