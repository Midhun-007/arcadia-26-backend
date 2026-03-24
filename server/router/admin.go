package router

import (
	controller "github.com/delta/arcadia-backend-v2/server/controller/admin"
	"github.com/delta/arcadia-backend-v2/server/middleware"
	"github.com/gin-gonic/gin"
)

func adminRouter(superRoute *gin.RouterGroup) {
	adminRoutes := superRoute.Group("/admin")

	adminRoutes.POST("/login", controller.AdminLoginPOST)

	adminRoutes.Use(middleware.Auth)
	{
		adminRoutes.GET("/verify", controller.AdminVerifyGET)
		adminRoutes.GET("/constants", controller.GetConstantsGET)
	}
}
