package match

import (
	"time"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"
)

func CreateMatch(
	matchID string,
	player1 *model.User,
	player2 *model.User,
	state *dto.GameStateDTO,
	matchType core.MatchType,
) *dto.Match {

	return &dto.Match{
		MatchID: matchID,

		Player1ID: player1.ID,
		Player2ID: player2.ID,

		Player1Trophies: player1.Trophies,
		Player2Trophies: player2.Trophies,

		MatchType: matchType,

		Game: state,

	IO: make(map[uint]dto.MatchIO),
		CreatedAt: time.Now(),
		Started: false,
	}
}