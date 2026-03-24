package actions

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
)

// Actions : Always Pass by Reference For Actions not by Value

// Executes an Array of Actions
func ExecuteActions(ctx *dto.EventDTO, actions []dto.Resolver) error {
	for _, action := range actions {
		if err := action(ctx); err != nil {
			return err
		}
	}
	return nil
}

// An Array of Actions which appear as a Base for Other Actions
func AttackActions(ctx *dto.EventDTO, player *dto.PlayerDTO,
	card *dto.CardDTO, cost int) error {
	if player == nil {
		return errors.New("missing player")
	}
	attackActions := []dto.Resolver{
		HasSufficientCharge(&card.Minicon, cost),
		ModifyCharge(&card.Minicon, -cost),
	}
	return ExecuteActions(ctx, attackActions)
}

func InitGame(state *dto.GameStateDTO) error {
	ctx := &dto.EventDTO{
		State:       state,
		Caster:      nil,
		Defender:    nil,
		Targets:     []*dto.TargetDTO{},
		HookManager: state.HookManager,
	} // Minimal Context

	startActions := []dto.Resolver{
		PlayMiniconCards(state.Player1, int(core.StartGameBoard)),
		PlayMiniconCards(state.Player2, int(core.StartGameBoard)),
		Shuffle(state.Player1),
		Shuffle(state.Player2),
		DrawCards(state.Player1, int(core.StartGameHand), false),
		DrawCards(state.Player2, int(core.StartGameHand), false),
	}
	return ExecuteActions(ctx, startActions)
}
