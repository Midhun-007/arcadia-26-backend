package score

import (
	"math"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func TacticalDraw(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	deck := state.GetCurrPlayer().Deck

	target := dto.ClientTargetDTO{
		Type: core.CastDeck,
	}

	cardScore := float64(0)
	for i, card := range deck {
		if i >= 4 {
			break
		}
		if card.ID != 13 {
			score, _ := GetCardScore(state, card.ID, true)
			if cardScore > score {
				cardScore = score
				target.ID = card.EntityID
			}
		}
	}

	return cardScore, []dto.ClientTargetDTO{target}
}

func CountermindGambit(healthPercent float64, costReduce int, chargeAdd int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		target := dto.ClientTargetDTO{
			Type: core.CastBoard,
		}

		miniconPercent := float64(-1)
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			percent := float64(card.Minicon.Health) / float64(card.Minicon.MaxHealth) * 100
			if miniconPercent == -1 || percent < miniconPercent {
				target.ID = card.EntityID
				miniconPercent = percent
			}
		}

		return Score["CountermindGambit"] * (100 - miniconPercent), []dto.ClientTargetDTO{target}
	}
}

func PivotFormation(dmgPerShield int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board

		shield := 0
		for _, card := range board {
			if card == nil || card.Minicon == nil {
				continue
			}
			shield += int(card.Minicon.Shield)
		}

		return Score["PivotFormation"] * float64(shield), []dto.ClientTargetDTO{}
	}
}

func ReconstructSequence(discard int, draw int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		hand := state.GetCurrPlayer().Hand
		if len(hand) < discard+1 {
			return 0, []dto.ClientTargetDTO{}
		}

		targets := make([]dto.ClientTargetDTO, discard)
		for i := 0; i < discard; i++ {
			targets[i] = dto.ClientTargetDTO{Type: core.CastHand}
		}

		// Pick the weakest cards to discard
		minScore := math.Inf(1)
		sMinScore := math.Inf(1)

		for _, card := range hand {
			if card == nil || card.ID == 17 { // Skip itself
				continue
			}

			score, _ := GetCardScore(state, card.ID, true)

			if score < minScore {
				sMinScore = minScore
				targets[1].ID = targets[0].ID

				minScore = score
				targets[0].ID = card.EntityID
			} else if score < sMinScore {
				sMinScore = score
				targets[1].ID = card.EntityID
			}
		}

		if math.IsInf(sMinScore, 1) {
			return 0, []dto.ClientTargetDTO{}
		}

		if minScore+sMinScore > Score["ReconstructSequence"] {
			return 0, []dto.ClientTargetDTO{}
		}

		return Score["ReconstructSequence"], targets
	}
}

func GamblersSequence(draw int, discard int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		freeSize := float64(player.MaxHandSize - uint(len(player.Hand)))

		if len(player.Hand) < 2 {
			return 0, []dto.ClientTargetDTO{}
		}

		minScore := math.Inf(1)
		var weakestEntityID uint
		found := false

		for _, card := range player.Hand {
			if card.ID == 25 {
				continue
			}

			score, _ := GetCardScore(state, card.ID, true)
			if score < minScore {
				minScore = score
				weakestEntityID = card.EntityID
				found = true
			}
		}

		if !found {
			return 0, []dto.ClientTargetDTO{}
		}

		target := dto.ClientTargetDTO{
			Type: core.CastHand,
			ID:   weakestEntityID,
		}

		if minScore < freeSize {
			return Score["GamblerSequence"] * freeSize, []dto.ClientTargetDTO{target}
		}
		return Score["GamblerSequence"] / 2, []dto.ClientTargetDTO{target}
	}
}

func RechargePulse(charge int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		board := state.GetCurrPlayer().Board
		miniconCnt := 0
		for _, card := range board {
			if card != nil && card.Minicon != nil {
				miniconCnt++
			}
		}
		if miniconCnt > 0 {
			return core.MustPlay, []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func TurnSkipTether(charge int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		if state.GetCurrPlayer().GetBoardSize() > 0 {
			return Score["OverclockSurge"], []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func FalseInitiative(turns int) func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
		if state.GetCurrPlayer().GetBoardSize() > 0 {
			return core.MustPlay / 2, []dto.ClientTargetDTO{}
		}
		return 0, []dto.ClientTargetDTO{}
	}
}

func PremonitionGrid(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	return core.MustPlay, []dto.ClientTargetDTO{}
}

func AstrologicalDrift(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	hand := state.GetCurrPlayer().Hand
	score := float64(0)
	for _, card := range hand {
		if card == nil || card.ID == 26 {
			continue
		}
		cardScore, _ := GetCardScore(state, card.ID, true)
		cardScore += score
	}

	if float64(len(hand))*Score["AstrologicalDrift"] < score {
		return 0, []dto.ClientTargetDTO{}
	}
	return core.MustPlay, []dto.ClientTargetDTO{}
}

func OverclockSurge(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	boardSize := state.GetCurrPlayer().GetBoardSize()
	if boardSize == int(state.GetCurrPlayer().MaxMiniconSlots) {
		return core.MustPlay, []dto.ClientTargetDTO{}
	}
	return Score["OverclockSurge"] * float64(boardSize), []dto.ClientTargetDTO{}
}

func DumpsterDiving(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	oppDiscard := state.GetDefPlayer().Discard
	if len(oppDiscard) == 0 {
		return 0, []dto.ClientTargetDTO{}
	}

	target := dto.ClientTargetDTO{
		Type: core.DefDiscard,
	}

	maxScore := float64(0)
	for _, card := range oppDiscard {
		if card.Type == core.MiniconCard {
			continue
		}

		score, _ := GetCardScore(state, card.ID, true)
		if score > maxScore {
			maxScore = score
			target.ID = card.EntityID
		}
	}

	baseScore := Score["DumpsterDiving"]
	if maxScore > baseScore {
		return maxScore, []dto.ClientTargetDTO{target}
	}
	return 0, []dto.ClientTargetDTO{}
}

func ErosionRitual(state *dto.GameStateDTO) (float64, []dto.ClientTargetDTO) {
	player := state.GetCurrPlayer()
	if player == nil {
		return 0, []dto.ClientTargetDTO{}
	}
	board := player.Board
	
	boardSize := player.GetBoardSize()
	if boardSize == 0 {
		return 0, []dto.ClientTargetDTO{}
	}

	target := dto.ClientTargetDTO{
		Type: core.CastBoard,
	}

	minHealth := -1
	found := false
	for _, card := range board {
		if card == nil || card.Minicon == nil {
			continue
		}
		if minHealth == -1 || int(card.Minicon.Health) < minHealth {
			minHealth = int(card.Minicon.Health)
			target.ID = card.EntityID
			found = true
		}
	}

	if !found {
		return 0, []dto.ClientTargetDTO{}
	}

	emptySlots := int(player.MaxMiniconSlots) - boardSize
	rubblettes := emptySlots + 1 
	
	if rubblettes <= 0 {
		return 0, []dto.ClientTargetDTO{}
	}

	ritualGain := float64(rubblettes) * Score["Minicon"]
	sacrificeLoss := float64(minHealth)

	if ritualGain > sacrificeLoss {
		return Score["ErosionRitual"] + (ritualGain - sacrificeLoss), []dto.ClientTargetDTO{target}
	}

	return 0, []dto.ClientTargetDTO{}
}
