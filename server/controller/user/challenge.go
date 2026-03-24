package controller

import (
	"encoding/json"
	"log"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
	"github.com/delta/arcadia-backend-v2/server/helper/match"
	"github.com/delta/arcadia-backend-v2/server/helper/player"
	"github.com/delta/arcadia-backend-v2/server/model"
)

func handleChallengeRequest(from uint, to uint) {
	log.Printf("CHALLENGE REQUEST from=%d to=%d\n", from, to)
	target, ok := player.ActivePlayersManager.GetPlayer(to)
	if !ok {
		log.Println("Challenge target not found:", to)
		return // target offline
	}

	msg, _ := json.Marshal(Message{
		Type: "CHALLENGE",
		Payload: mustJSON(ChallengeFormat{
			Challengetype: ChallengeRequest,
			Challenger:    from,
			Challengee:    to,
		}),
	})

	target.WriteChannel <- msg
}

func handleChallengeReject(challenger uint) {
	p, ok := player.ActivePlayersManager.GetPlayer(challenger)
	if !ok {
		return
	}

	msg, _ := json.Marshal(Message{
		Type: "CHALLENGE",
		Payload: mustJSON(ChallengeResponse{
			Status:  "rejected",
			Message: "Challenge rejected",
		}),
	})

	p.WriteChannel <- msg
}

func handleChallengeAccept(challengee uint, challenger uint) {
	db := database.GetDB()

	var p1 model.User
	var p2 model.User

	if err := db.First(&p1, challenger).Error; err != nil {
		log.Println(err)
		return
	}
	if err := db.First(&p2, challengee).Error; err != nil {
		log.Println(err)
		return
	}

	matchID := match.NextMatchID()

	tx := db.Begin()
	state, err := begin.CreateGameState(tx, p1.ID, p2.ID)
	if err != nil {
		tx.Rollback()
		log.Println(err)
		return
	}
	tx.Commit()

	m := match.CreateMatch(
		matchID,
		&p1,
		&p2,
		&state,
		core.MultiPlayer,
	)

	match.Manager.AddMatch(m)

	sendMatchStart(challenger, matchID)
	sendMatchStart(challengee, matchID)
}

func sendMatchStart(userID uint, matchID string) {
	p, ok := player.ActivePlayersManager.GetPlayer(userID)
	if !ok {
		return
	}

	msg, _ := json.Marshal(Message{
		Type: "MATCH_START",
		Payload: mustJSON(map[string]interface{}{
			"matchId": matchID,
		}),
	})

	p.WriteChannel <- msg
}
