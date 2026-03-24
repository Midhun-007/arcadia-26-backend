package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/delta/arcadia-backend-v2/server/bot"
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/game/actions"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers"
	"github.com/delta/arcadia-backend-v2/utils"
)

func TCGEngine(ctx context.Context, manager *dto.MatchManager, match *dto.Match,
	input <-chan []byte, output chan<- []byte) error {
	log := utils.GetFunctionLogger("TCG Engine")

	state := match.Game
	actions.InitGame(state)

	broadcast := func(current *dto.FrontGameStateDTO) {
		data, err := json.Marshal(current)
		if err != nil {
			log.Errorf("broadcast error: %v", err)
			return
		}
		select {
		case output <- data:
		case <-ctx.Done():
		}
	}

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

	state.IsDungeon = true

	event, err := resolvers.CreateEvent(state, 0, nil, nil)
	if err != nil {
		sendError(ctx, output, err.Error())
		return err
	}
	if err := actions.StartTurn(event); err != nil {
		sendError(ctx, output, err.Error())
		return err
	}
	broadcast(state.ToFrontEnd())

	for {
		if state.GameOver.IsOver {
			break
		}

		player := state.GetCurrPlayer()
		IsUser := state.Turn%2 == 0

		// Bot Turn
		if !IsUser {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(500 * time.Millisecond):
				action := bot.GenerateBotAction(state)
				isOver, err := handleTurnAction(state, action, player, broadcastDiff, endMatch)
				if err != nil {
					utils.Criticalf("bot action error: %v for %d on %d", err, action.ResolverID, action.Type)
					sendError(ctx, output, err.Error())
					action = dto.ClientActionDTO{Type: core.EndTurn}
					isOver, _ = handleTurnAction(state, action, player, broadcastDiff, endMatch)
				}

				if isOver {
					break
				}
			}
		} else {
			// Player Turn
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
					sendError(ctx, output, err.Error())
				}
				continue
			case rawMsg, ok := <-input:
				if !ok {
					state.GameOver.IsOver = true
					break
				}

				var action dto.ClientActionDTO
				if err := json.Unmarshal(rawMsg, &action); err != nil {
					sendError(ctx, output, fmt.Sprintf("invalid client-action error : %v", err))
					continue
				}

				isOver, err := handleTurnAction(state, action, player, broadcastDiff, endMatch)
				if err != nil {
					sendError(ctx, output, err.Error())
					continue
				}

				if isOver {
					break
				}
			}
		}
	}
	return nil
}
