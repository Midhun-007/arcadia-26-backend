package helper

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
)

func GetUserRank(userID uint) (rank uint, err error) {
	var log = utils.GetFunctionLogger("GetUserRank")
	db := database.GetDB()

	var user model.User
	if err := db.First(&user, userID).Error; err != nil {
		log.Error(err)
		return 0, err
	}

	var count int64
	if err := db.Model(&model.User{}).Where("trophies > ?", user.Trophies).Count(&count).Error; err != nil {
		log.Error(err)
		return 0, err
	}

	return uint(count) + 1, nil
}

type UserScore struct {
	Member uint
	Score  float64
}

func GetUsersWithRankInRange(startRank uint, count uint) (results []UserScore, err error) {
	var log = utils.GetFunctionLogger("GetUsersWithRankInRange")
	db := database.GetDB()

	var users []model.User
	if err := db.Order("trophies DESC").Offset(int(startRank - 1)).Limit(int(count)).Find(&users).Error; err != nil {
		log.Error(err)
		return nil, err
	}

	for _, user := range users {
		results = append(results, UserScore{
			Member: user.ID,
			Score:  float64(user.Trophies),
		})
	}

	return results, nil
}

var ErrNoLineup = errors.New("No Lineup Set")

// Called by Matchmaking
func FindSuitors(userID uint) (suitorIDs []uint, err error) {
	var log = utils.GetFunctionLogger("FindSuitors")

	rank, err := GetUserRank(userID)
	if err != nil {
		log.Error(err)
		return nil, err
	}

	if rank == 0 {
		return nil, ErrNoLineup
	}

	rankrange, err := GetConstant("matchmaking_rank_range")
	if err != nil {
		log.Error(err)
		return nil, err
	}

	startRank := int(rank) - rankrange
	countRanks := uint(2*rankrange) + 1
	if startRank < 1 {
		countRanks = uint(rankrange) + rank
		startRank = 1
	}

	results, err := GetUsersWithRankInRange(uint(startRank), countRanks)
	if err != nil {
		log.Error(err)
		return nil, err
	}

	// ensure player doesnt fight himself
	for _, result := range results {
		if result.Member != userID {
			suitorIDs = append(suitorIDs, result.Member)
		}
	}

	return suitorIDs, nil
}
