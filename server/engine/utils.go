package engine

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers"
	"github.com/wI2L/jsondiff"
)

type PatchResponse struct {
	Patch        jsondiff.Patch      `json:"patch"`
	ClientAction dto.ClientActionDTO `json:"clientAction"`
	ActorPlayer  uint                `json:"actorPlayer,omitempty"`
}

type GlobalEventResponse struct {
	Event jsondiff.Patch `json:"event"`
	ID    uint           `json:"id"`
}

func sendError(ctx context.Context, out chan<- []byte, message string) {
	payload := map[string]string{
		"type":  "ERROR",
		"error": message,
	}
	data, _ := json.Marshal(payload)
	select {
	case out <- data:
	case <-ctx.Done():
	}
}

func CreateDelta(before dto.FrontGameStateDTO, after dto.FrontGameStateDTO, clientAction dto.ClientActionDTO, actor uint) ([]byte, error) {
	patch, err := jsondiff.Compare(before, after, jsondiff.LCS(), jsondiff.Rationalize())
	if err != nil {
		return nil, err
	}

	response := PatchResponse{
		Patch:        patch,
		ClientAction: clientAction,
		ActorPlayer:  actor,
	}

	return json.Marshal(response)
}

func CreateGlobalEvent(before dto.FrontGameStateDTO, after dto.FrontGameStateDTO, eventID uint) ([]byte, error) {
	patch, err := jsondiff.Compare(before, after, jsondiff.LCS(), jsondiff.Rationalize())
	if err != nil {
		return nil, err
	}

	response := GlobalEventResponse{
		ID:    eventID,
		Event: patch,
	}

	return json.Marshal(response)
}

func handleTurnAction(state *dto.GameStateDTO, action dto.ClientActionDTO,
	player *dto.PlayerDTO, broadcastDiff func([]byte), endMatch func() error) (bool, error) {
	before := *state.ToFrontEnd()
	rollback := *state.Clone()

	event, err := resolvers.CreateEvent(state, action.EntityID, action.TargetSlots, action.Element)
	if err != nil {
		return false, err
	}

	switch action.Type {
	case core.PlayCard:
		card := player.GetCard(action.EntityID)
		if err := actions.PlayCard(player, action.EntityID)(event); err != nil {
			return false, err
		}
		if card.Type != core.MiniconCard {
			if r := resolvers.CardRegistry[action.ResolverID]; r != nil {
				if err := r(event); err != nil {
					*state = rollback
					return false, err
				}
			}
		}
	case core.UseAttack:
		if !player.ValidateBoard(action.EntityID) {
			return false, fmt.Errorf("missing source in board")
		}
		resolver := resolvers.AttackRegistry[action.ResolverID]
		if resolver == nil {
			return false, fmt.Errorf("invalid attack")
		}

		if err := resolver(event); err != nil {
			*state = rollback
			return false, err
		}

		player.Metadata.IsAttack = false
		player.Metadata.Attacks--
		if player.Metadata.Attacks == 0 {
			if err := actions.EndTurn(event); err != nil {
				*state = rollback
				return false, err
			}
		}
	case core.EndTurn:
		event, err := resolvers.CreateEvent(state, 0, nil, nil)
		if err != nil {
			return false, err
		}
		if err := actions.EndTurn(event); err != nil {
			*state = rollback
			return false, err
		}
	case core.DoResign:
		state.GameOver.IsOver = true
	default:
		return false, fmt.Errorf("invalid action")
	}

	if state.GameOver.IsOver {
		defender := state.GetDefPlayer()
		state.GameOver.WinnerID = defender.ID
		if defender.GetBoardSize() == 0 || len(defender.Deck) == 0 {
			state.GameOver.WinnerID = player.ID
		}

		if err := endMatch(); err != nil {
			return false, err
		}
	}

	player.Metadata.Events++
	after := *state.ToFrontEnd()
	
	delta, err := CreateDelta(before, after, action, player.ID)
	if err != nil {
		return false, err
	}
	broadcastDiff(delta)
	return state.GameOver.IsOver, nil
}
