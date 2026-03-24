package router

import (
	controller "github.com/delta/arcadia-backend-v2/server/controller/user"
	"github.com/delta/arcadia-backend-v2/server/middleware"
	"github.com/gin-gonic/gin"
)

// Router for the User entity
func userRouter(superRoute *gin.RouterGroup) {
	userRoutes := superRoute.Group("/user")

	userRoutes.POST("/auth", controller.AuthUserPOST)

	//TODO
	//Route only for testing. Remove in Prod
	userRoutes.POST("/webAuth", controller.EmailAuth)

	userRoutes.Use(middleware.Auth)
	userRoutes.Use(middleware.UserRateLimiter())
	{
		userRoutes.GET("/ws", controller.HandleActivePlayer)
		userRoutes.POST("/firstLogin", controller.ChangeFirstLoginStatus)
		userRoutes.POST("/signup/complete", controller.SignUpUserPOST)
		userRoutes.GET("/profile", controller.GetProfileGET)
		userRoutes.PATCH("/profile/update", controller.UpdateUserProfilePATCH)
		userRoutes.POST("/daily-bonus", controller.DailyBonusPOST)
		userRoutes.GET("/referral-code", controller.GetReferralCodeGET)

	}
}
