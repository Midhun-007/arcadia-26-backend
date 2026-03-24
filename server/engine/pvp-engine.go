package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers"
	"github.com/delta/arcadia-backend-v2/utils"
)

type ServerInput struct {
	PlayerID uint
	Payload  []byte
}

func TCGEnginePvP(
	ctx context.Context,
	manager *dto.MatchManager,
	match *dto.Match,
	input <-chan ServerInput,
	output chan<- []byte,
) error {

	log := utils.GetFunctionLogger("TCGEnginePvP")

	state := match.Game
	actions.InitGame(state)

	broadcastDiff := func(diff []byte) {
		select {
		case output <- diff:
		case <-ctx.Done():
		}
	}

	endMatch := func() error {
		err := EndMatch(manager, match, state.GameOver.WinnerID)
		if err != nil {
			log.Errorln("failed to terminate match : ", err.Error())
			sendError(ctx, output, err.Error())
			return err
		}
		return nil
	}

	// Initial full state
	state.IsDungeon = false
	event, err := resolvers.CreateEvent(state, 0, nil, nil)
	if err != nil {
		sendError(ctx, output, err.Error())
		return err
	}
	if err := actions.StartTurn(event); err != nil {
		sendError(ctx, output, err.Error())
		return err
	}

	initState, _ := json.Marshal(state.ToFrontEnd())
	select {
	case output <- initState:
	case <-ctx.Done():
		return nil
	}

	for {
		if state.GameOver.IsOver {
			break
		}
		player := state.GetCurrPlayer()

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(60 * time.Second):
			payload := map[string]string{
				"type":    "TIMEOUT",
				"message": "TURN_TIMEOUT",
			}
			data, _ := json.Marshal(payload)
			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}

			action := dto.ClientActionDTO{Type: core.EndTurn}
			_, err := handleTurnAction(state, action, player, broadcastDiff, endMatch)
			if err != nil {
				log.Errorln("failed to handle timeout end turn: ", err.Error())
				return err
			}
			continue

		case rawMsg, ok := <-input:
			if !ok {
				state.GameOver.IsOver = true
				return nil
			}

			var action dto.ClientActionDTO
			if err := json.Unmarshal(rawMsg.Payload, &action); err != nil {
				sendError(ctx, output, fmt.Sprintf("invalid client-action error : %v", err))
				continue
			}

			_, err := handleTurnAction(state, action, player, broadcastDiff, endMatch)
			if err != nil {
				sendError(ctx, output, err.Error())
				continue
			}
		}
	}
	return nil
}
