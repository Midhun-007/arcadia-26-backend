package attack_score

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

func WindUpPunch(cost int, delta int, gain int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(delta), []dto.ClientTargetDTO{target}
	}
}

func TempestBreaker(cost int, delta int, extra int) func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
	return func(state *dto.GameStateDTO, source *dto.CardDTO) (float64, []dto.ClientTargetDTO) {
		if source == nil {
			return 0, []dto.ClientTargetDTO{}
		}
		target := dto.ClientTargetDTO{
			ID:   0,
			Type: core.DefBoard,
		}

		extraCharge := int(source.Minicon.Charge) - 4
		target.ID = GetAtkTarget(state)
		if target.ID == 0 {
			return 0, []dto.ClientTargetDTO{}
		}
		return float64(delta + (extra * extraCharge)), []dto.ClientTargetDTO{target}
	}
}
