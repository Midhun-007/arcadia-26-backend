package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func MagneticDraw(cost int, delta int, card int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		if source == nil {
			return 0, []dto.ClientTargetDTO{}
		}
		player := state.GetCurrPlayer()
		healScore := AtkScore["Heal"] * min(float64(source.Minicon.MaxHealth-source.Minicon.Health), float64(delta))
		if len(player.Hand) < int(player.MaxHandSize) {
			return healScore + float64(card)*AtkScore["Draw"], []dto.ClientTargetDTO{}
		}
		return healScore, []dto.ClientTargetDTO{}
	}
}

func MagneticFlow(cost int, delta int, shield int, charge int, extra int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		player := state.GetCurrPlayer()
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}

		castTarget := dto.ClientTargetDTO{
			ID:   0,
			Type: core.CastBoard,
		}

		currentCharge := 0
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			if currentCharge <= int(card.Minicon.Charge) && card.Minicon.Element.Name == core.Geo {
				castTarget.ID = card.EntityID
				currentCharge = int(card.Minicon.Charge)
			}
		}
		if castTarget.ID != 0 {
			return float64(delta) + float64(shield)*AtkScore["Shield"] + float64(charge+extra)*AtkScore["Charge"],
				[]dto.ClientTargetDTO{target, castTarget}
		}

		currentCharge = 0
		for _, card := range player.Board {
			if card == nil || card.Minicon == nil {
				continue
			}

			if currentCharge <= int(card.Minicon.Charge) {
				castTarget.ID = card.EntityID
				currentCharge = int(card.Minicon.Charge)
			}
		}
		if castTarget.ID != 0 {
			return float64(delta) + float64(shield)*AtkScore["Shield"] + float64(charge)*AtkScore["Charge"], []dto.ClientTargetDTO{target, castTarget}
		}
		return float64(delta), []dto.ClientTargetDTO{target}
	}
}