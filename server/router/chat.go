package router

import (
	controller "github.com/delta/arcadia-backend-v2/server/controller/general"
	"github.com/delta/arcadia-backend-v2/server/middleware"
	"github.com/gin-gonic/gin"
)

func chatRoutes(superRoute *gin.RouterGroup) {
	chatRoutes := superRoute.Group("/chat")

	chatRoutes.Use(middleware.Auth)
	chatRoutes.Use(middleware.UserRateLimiter())
	{
		chatRoutes.GET("/load", controller.LoadChatMessagesGET)
		chatRoutes.POST("/report", controller.ReportUser)
		chatRoutes.GET("/ws", controller.WorldChatWebSocket)
	}
}
