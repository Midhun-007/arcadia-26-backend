package controller

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/gin-gonic/gin"
)

type LeaderboardRow struct {
	UserID    uint   `json:"userId"`
	Username  string `json:"username"`
	Trophies  uint   `json:"trophies"`
	Rank      uint   `json:"rank"`
	AvatarURL string `json:"avatarUrl"`
}

func GetLeaderboard(c *gin.Context) {
	const MAX_LEADERBOARD_USERS = 1000

	db := database.GetDB()

	var users []model.User
	if err := db.
		Preload("Avatar").
		Where("id NOT IN (SELECT user_id FROM dungeon_masters)").
		Order("trophies DESC").
		Limit(MAX_LEADERBOARD_USERS).
		Find(&users).Error; err != nil {

		helper.SendResponse(c, http.StatusInternalServerError, gin.H{
			"error": "could not fetch leaderboard",
		})
		return
	}

	leaderboard := make([]LeaderboardRow, 0, len(users))

	for i, user := range users {
		leaderboard = append(leaderboard, LeaderboardRow{
			UserID:    user.ID,
			Username:  user.Username,
			Trophies:  uint(user.Trophies),
			Rank:      uint(i + 1),
			AvatarURL: user.Avatar.ImageLink,
		})
	}

	helper.SendResponse(c, http.StatusOK, gin.H{
		"leaderboard": leaderboard,
		"limit":       MAX_LEADERBOARD_USERS,
	})
}
