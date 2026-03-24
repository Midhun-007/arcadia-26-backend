package router

import (
	deck "github.com/delta/arcadia-backend-v2/server/controller/deck"
	"github.com/delta/arcadia-backend-v2/server/middleware"

	"github.com/gin-gonic/gin"
)

func deckRoutes(superRoute *gin.RouterGroup) {
	deckRoutes := superRoute.Group("/deck")

	deckRoutes.Use(middleware.Auth)
	deckRoutes.Use(middleware.UserRateLimiter())
	{
		deckRoutes.POST("/default/:deckId", deck.DefaultDeck)
		deckRoutes.GET("/owned-cards", deck.GetOwnedCardsResponseListFromCards)

		deckRoutes.POST("/create-deck", deck.CreateDeck)

		deckRoutes.GET("/number-of-decks", deck.NumberOfDecks)
		deckRoutes.GET("/deck-names", deck.GetDeckNames)

		deckRoutes.GET("/deck-cards/:deckId", deck.GetDeckCards)

		deckRoutes.POST("/deck/update", deck.UpdateDeck)
	}
}
