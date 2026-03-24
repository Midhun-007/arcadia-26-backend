package helper

import (
	"math"
)

const (
	BASE_K_FACTOR = 48
	BOT_STRENGTH  = 1
)

// CalculateTrophies implements ELO rating system
// result should be 0 for draw, 1 for player 1 win, 2 for player 2 win
func CalculateELOTrophies(player1Trophies int, player2Trophies int, result int) (newPlayer1Trophies int, newPlayer2Trophies int, player1TrophyChange int, player2TrophyChange int) {
	// Calculate expected scores
	expectedPlayer1 := 1.0 / (1.0 + math.Pow(10, float64(player2Trophies-player1Trophies)/400.0))
	expectedPlayer2 := 1.0 / (1.0 + math.Pow(10, float64(player1Trophies-player2Trophies)/400.0))

	// Initialize scores based on the match result
	var player1Score, player2Score float64
	switch result {
	case 0: // draw
		player1Score = 0.5
		player2Score = 0.5
	case 1: // Player 1 wins
		player1Score = 1.0
		player2Score = 0.0
	case 2: // Player 2 wins
		player1Score = 0.0
		player2Score = 1.0
	}

	kFactor := BASE_K_FACTOR
	if BOT_STRENGTH > 1 {
		if result == 1 {
			kFactor = int(float64(BASE_K_FACTOR) * BOT_STRENGTH) // Increase ELO gain
		} else if result == 2 {
			kFactor = int(float64(BASE_K_FACTOR) / BOT_STRENGTH)
		}
	}

	// Calculate new ratings
	newPlayer1TrophiesFloat := float64(player1Trophies) + float64(kFactor)*(player1Score-expectedPlayer1)
	newPlayer2TrophiesFloat := float64(player2Trophies) + float64(kFactor)*(player2Score-expectedPlayer2)

	// Round ratings
	newPlayer1Trophies = int(math.Round(newPlayer1TrophiesFloat))
	newPlayer2Trophies = int(math.Round(newPlayer2TrophiesFloat))

	// Calculate changes
	player1TrophyChange = newPlayer1Trophies - player1Trophies
	player2TrophyChange = newPlayer2Trophies - player2Trophies

	// Return the updated trophies and changes
	return newPlayer1Trophies, newPlayer2Trophies, player1TrophyChange, player2TrophyChange
}
