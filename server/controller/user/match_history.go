package controller

import (
	"fmt"
	// "log"
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"

	"github.com/gin-gonic/gin"
)

func GetMatchHistory(c *gin.Context) {
	db := database.GetDB()

	userIDAny, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userID := userIDAny.(uint)

	var history []model.MatchHistory

	err := db.
		Preload("Player1").
		Preload("Player1.Avatar").
		Preload("Player2").
		Preload("Player2.Avatar").
		Where(
			"player1_id = ? OR player2_id = ?",
			userID, userID,
		).
		Order("created_at DESC").
		Find(&history).Error

	if err != nil {
		fmt.Println("Error fetching match history:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch match history"})
		return
	}

	response := make([]gin.H, 0, len(history))

	for _, match := range history {
		var opponent *model.User
		var isWinner bool

		if match.Player1ID == userID {
			opponent = &match.Player2
			isWinner = match.Result == 0
		} else {
			opponent = &match.Player1
			isWinner = match.Result == 1
		}

		var opponentURL string
		var opponentUsername string

		if opponent != nil {
			opponentUsername = opponent.Name
			if opponent.Avatar.ID != 0 {
				opponentURL = opponent.Avatar.ImageLink
			}
		}

		response = append(response, gin.H{
			"matchID":            match.MatchID,
			"matchType":          match.MatchType,
			"isWinner":           isWinner,
			"trophies": func() int {
				if isWinner {
					return int(match.WinnerTrophies)
				}
				return -int(match.LoserTrophies)
			}(),
			"coins": func() uint {
				if isWinner {
					return match.WinnerCoins
				}
				return match.LoserCoins
			}(),
			"playedAt":           match.CreatedAt,
			"opponentUsername":   opponentUsername,
			"opponentURL":        opponentURL,
		})
	}

	helper.SendResponse(c, http.StatusOK, gin.H{
		"history": response,
	})
}