package router

import (
	"github.com/gin-gonic/gin"

	user "github.com/delta/arcadia-backend-v2/server/controller/user"
	"github.com/delta/arcadia-backend-v2/server/helper/match"
	"github.com/delta/arcadia-backend-v2/server/middleware"
)

func matchRoutes(superRoute *gin.RouterGroup) {
	matchRoutes := superRoute.Group("/match")

	matchRoutes.Use(middleware.Auth)
	matchRoutes.Use(middleware.UserRateLimiter())
	{
		matchRoutes.GET("/pvp/:matchID", match.MatchWSHandler)
		matchRoutes.GET("/dungeon/:dungeonID", match.DungeonWSHandler)
		matchRoutes.GET("/history", user.GetMatchHistory)
	}
}
