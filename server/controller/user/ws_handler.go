package controller

import (
	"encoding/json"

	"github.com/delta/arcadia-backend-v2/server/helper/player"
)

func handlePlayerData(p *player.Player) {
	for raw := range p.ReadChannel {
		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "CHALLENGE":
			handleChallengeMessage(p, msg.Payload)
		}
	}
}

func handleChallengeMessage(p *player.Player, payload json.RawMessage) {
	var req ChallengeFormat
	if err := json.Unmarshal(payload, &req); err != nil {
		return
	}

	switch req.Challengetype {
	case ChallengeRequest:
		handleChallengeRequest(p.UserId, req.Challengee)

	case ChallengeAccept:
		handleChallengeAccept(p.UserId, req.Challenger)

	case ChallengeReject:
		handleChallengeReject(req.Challenger)
	}
}
