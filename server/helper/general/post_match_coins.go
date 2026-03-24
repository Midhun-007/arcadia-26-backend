// package helper

// import (
// 	"fmt"
// 	"math"

// 	"github.com/delta/arcadia-backend-v2/utils"
// )

// func CalculateCoinsGain(attRank uint, defRank uint, attSurvivors int, defSurvivors int) (attCoins uint, defCoins uint) {

// 	params := map[string]interface{}{
// 		"attRank":      attRank,
// 		"defRank":      defRank,
// 		"attSurvivors": attSurvivors,
// 		"defSurvivors": defSurvivors,
// 	}

// 	var log = utils.GetFunctionLoggerWithFields("CalculateTrophyGain", params)

// 	miniconsInLineup, err := GetConstant("minicons_in_lineup")
// 	if err != nil {
// 		log.Error("Error fetching constant minicons_in_lineup")
// 		return 0, 0
// 	}

// 	rankRangeInt, err := GetConstant("matchmaking_rank_range")
// 	if err != nil {
// 		log.Error("Error fetching constant matchmaking_rank_range")
// 		return 0, 0
// 	}
// 	rankRange := float32(rankRangeInt)

// 	minCoinGain, err := GetConstant("min_coin_gain")
// 	if err != nil {
// 		log.Error("Error fetching constant min_coin_gain")
// 		return 0, 0
// 	}

// 	coinRangeInt, err := GetConstant("coin_gain_range")
// 	if err != nil {
// 		log.Error("Error fetching constant coin_gain_range")
// 		return 0, 0
// 	}
// 	coinRange := float32(coinRangeInt)

// 	// Determine Winners' Coins
// 	winnerCoins := float32(0)
// 	rankDiff := float32(0)

// 	if attSurvivors > defSurvivors {
// 		rankDiff = float32(int(attRank) - int(defRank))
// 	} else {
// 		rankDiff = float32(int(defRank) - int(attRank))
// 	}

// 	// Main factor = Difference in Ranks
// 	if attSurvivors != defSurvivors {
// 		winnerCoins = calculateRankDiffCoins(rankDiff, rankRange, coinRange)
// 	} else {
// 		winnerCoins = float32(minCoinGain)
// 	}

// 	// Secondary Factor = proportional to number of surviving minicons
// 	survivorCoins := (float32(math.Abs(float64(attSurvivors-defSurvivors))/
// 		float64(miniconsInLineup)) * coinRange)

// 	winnerCoins += survivorCoins

// 	if winnerCoins > coinRange {
// 		winnerCoins = coinRange
// 	}
// 	loserCoins := minCoinGain

// 	if attSurvivors > defSurvivors {
// 		log.Debug(fmt.Sprintf("att Won, att_Coins = %d, Def_Coins= %d",
// 			uint(winnerCoins), uint(loserCoins)))

// 		return uint(winnerCoins), uint(loserCoins)
// 	} else if attSurvivors == defSurvivors {
// 		log.Debug(fmt.Sprintf("The match was a draw, att_Coins = %d, def_Coins = %d", uint(winnerCoins), uint(loserCoins)))

// 		return uint(winnerCoins), uint(loserCoins)
// 	}
// 	log.Debug(fmt.Sprintf("def Won, att_Coins = %d, def_Coins= %d",
// 		(uint(loserCoins)), uint(winnerCoins)))

// 	return uint(loserCoins), (uint(winnerCoins))
// }

// func calculateRankDiffCoins(rankdiff float32, rankRange float32, coinRange float32) (initCoinGain float32) {

// 	if rankdiff >= -0.3*rankRange && rankdiff <= 0.3*rankRange {
// 		return 0.5 * coinRange
// 	} else if rankdiff >= -0.7*rankRange && rankdiff <= -0.4*rankRange {
// 		return 0.7 * coinRange
// 	} else if rankdiff <= -0.8*rankRange {
// 		return 0.9 * coinRange
// 	} else if rankdiff >= 0.4*rankRange && rankdiff <= 0.7*rankRange {
// 		return 0.3 * coinRange
// 	} else if rankdiff >= 0.8*rankRange {
// 		return 0.1 * coinRange
// 	}

//		return 0
//	}

package helper

import (
	"math"
)

const (
	SMALLTROPHYDIFFERENCE = 100
)

// CalculateCoins calculates the coin rewards for player1 and player2 based on their trophies and match result.
// Returns:
// - player1CoinsGain: Coins gained by player1
// - player2CoinsGain: Coins gained by player2
// result -> 0 for draw , 1 for player1 win, 2 for player2 win
func CalculateCoins(player1Trophies uint, player2Trophies uint, result int) (player1CoinsGain int, player2CoinsGain int) {
	// Define constants for minimum and maximum coin rewards
	const (
		BASE_COIN_REWARD        = 200  // Base coins for the winner
		MAX_EXTRA_COINS         = 100  // Maximum additional coins for the winner with lower trophies
		MIN_COIN_REWARD         = 50  // Minimum coins for the loser
		COIN_DIFFERENCE_FACTOR  = 0.5 // Factor for adjusting coins based on trophy difference
		LOW_TROPHY_BONUS_FACTOR = 0.5 // Bonus multiplier if winner has lower trophies
		LOSER_COIN_VARIANCE     = 0.5 // Percentage of trophy difference to add to loser coins
	)

	// Calculate trophy difference
	trophyDifference := math.Abs(float64(player1Trophies) - float64(player2Trophies))

	// Calculate base rewards
	var winnerCoins, loserCoins int
	if trophyDifference <= SMALLTROPHYDIFFERENCE {
		// Small trophy difference
		winnerCoins = BASE_COIN_REWARD + int(COIN_DIFFERENCE_FACTOR*trophyDifference)
		loserCoins = MIN_COIN_REWARD + int(LOSER_COIN_VARIANCE*trophyDifference)
	} else {
		// Large trophy difference
		winnerCoins = BASE_COIN_REWARD + MAX_EXTRA_COINS
		loserCoins = MIN_COIN_REWARD + int(LOSER_COIN_VARIANCE*trophyDifference/2) // Smaller adjustment for large differences
	}

	// Ensure loser's coins do not exceed a reasonable percentage of the winner's coins
	if loserCoins > int(0.75*float64(winnerCoins)) {
		loserCoins = int(0.75 * float64(winnerCoins))
	}

	// Apply bonus for low-trophy winner
	if result == 1 && player1Trophies < player2Trophies {
		winnerCoins += int(LOW_TROPHY_BONUS_FACTOR * float64(MAX_EXTRA_COINS))
	} else if result == 2 && player2Trophies < player1Trophies {
		winnerCoins += int(LOW_TROPHY_BONUS_FACTOR * float64(MAX_EXTRA_COINS))
	}

	// Handle result cases
	switch result {
	case 1: // Player1 wins
		return winnerCoins, loserCoins
	case 2: // Player2 wins
		return loserCoins, winnerCoins
	case 0: // Draw
		// Equal rewards for both players
		drawReward := BASE_COIN_REWARD / 2
		return drawReward, drawReward
	}

	// Default return values (should not be reached)
	return 0, 0
}
