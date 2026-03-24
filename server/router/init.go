package router

import (
	"time"

	"github.com/delta/arcadia-backend-v2/config"
	docs "github.com/delta/arcadia-backend-v2/docs"
	controller "github.com/delta/arcadia-backend-v2/server/controller/general"
	"github.com/delta/arcadia-backend-v2/server/middleware"
	"github.com/delta/arcadia-backend-v2/server/runtime"
	"github.com/delta/arcadia-backend-v2/server/worldchat"
	"github.com/gin-gonic/gin"
	cors "github.com/itsjamie/gin-cors"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var Router *gin.Engine

// at top of file

func Init() {
	config := config.GetConfig()

	if config.AppEnv == "DOCKER" {
		gin.SetMode(gin.ReleaseMode)
		Router = gin.New()

		// Recovery
		Router.Use(gin.Recovery())
	} else {
		gin.SetMode(gin.DebugMode)
		Router = gin.Default()

	}
	runtime.WorldChatHub = worldchat.NewHub()
	go runtime.WorldChatHub.Run()
	go worldchat.StartChatPersistenceWorker(runtime.WorldChatHub.PersistChan)
	// Logger
	Router.Use(middleware.LoggerMiddleware)
	Router.Use(middleware.ContextEnricher())
	Router.Use(middleware.BrowserOnly())

	//allowedOrigins := config.AllowedOrigins
	Router.Use(cors.Middleware(cors.Config{
		Origins:         config.AllowedOrigins,
		Methods:         "GET, POST, PATCH, OPTIONS",
		RequestHeaders:  "Origin, Authorization, Content-Type",
		ExposedHeaders:  "",
		MaxAge:          50 * time.Second,
		Credentials:     false,
		ValidateHeaders: false,
	}))

	Router.Use(middleware.IPRateLimiter())
	{

		Router.GET("/", controller.Ping) // As a test controller
		docs.SwaggerInfo.BasePath = ""
		Router.GET("/"+config.SwaggerURL+"/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

		apiRoutes := Router.Group("/api")

		userRouter(apiRoutes)
		adminRouter(apiRoutes)
		auctionRouter(apiRoutes)
		generalRouter(apiRoutes)
		chatRoutes(apiRoutes)
		deckRoutes(apiRoutes)
		matchRoutes(apiRoutes)
		marketRoutes(apiRoutes)
	}

}
