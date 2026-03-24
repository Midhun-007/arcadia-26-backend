package router

import (
	controller "github.com/delta/arcadia-backend-v2/server/controller/auction"
	"github.com/delta/arcadia-backend-v2/server/middleware"
	"github.com/gin-gonic/gin"
)

func auctionRouter(superRoute *gin.RouterGroup) {
	auctionRoutes := superRoute.Group("/auction")

	auctionRoutes.Use(middleware.Auth)
	auctionRoutes.Use(middleware.UserRateLimiter())
	{
		auctionRoutes.POST("/sell-card", controller.SellMiniconPOST)
		auctionRoutes.GET("/ongoing-auction", controller.OngoingAuctionGET)
		auctionRoutes.GET("/currently-selling", controller.CardCurrentlySellingGET)
		auctionRoutes.PATCH("/add-bids", controller.AddBidPATCH)
		auctionRoutes.GET("/currently-bidding", controller.CurrentBiddingCardsGET)
		auctionRoutes.GET("/previously-sold", controller.CardPreviouslySoldGET)
		auctionRoutes.GET("/auction-history", controller.AuctionHistoryCardsGET)
		auctionRoutes.GET("/my-cards", controller.MyCardsGET)
	}
}
