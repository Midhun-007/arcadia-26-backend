package match

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/delta/arcadia-backend-v2/server/dto"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	ws "github.com/delta/arcadia-backend-v2/server/helper/websocket"
	"github.com/delta/arcadia-backend-v2/utils"
)

func MatchWSHandler(c *gin.Context) {
	log := utils.GetFunctionLogger("MatchWSHandler")

	userID, ok := c.MustGet("userID").(uint)
	if !ok {
		helper.SendError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	matchID := c.Param("matchID")

	m, ok := Manager.GetMatch(matchID)
	if !ok {
		helper.SendError(c, http.StatusNotFound, "match not found")
		return
	}

	if userID != m.Player1ID && userID != m.Player2ID {
		helper.SendError(c, http.StatusForbidden, "You are not a player in this match")
		return
	}

	conn, err := ws.GetUpgrader().Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Errorf("upgrade error: %v", err)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer conn.Close()

	readChan := make(chan []byte, 16)
	writeChan := make(chan []byte, 16)

	if err := m.AttachIO(userID, dto.MatchIO{
		Input:  readChan,
		Output: writeChan,
	}); err != nil {
		return
	}

	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		ws.ReadRoutine(ctx, conn, readChan)
	}()
	
	go func() {
		defer wg.Done()
		ws.WriteRoutine(ctx, conn, writeChan)
	}()

	connectedMsg := map[string]string{
		"type":    "MATCH_CONNECTED",
		"matchId": matchID,
	}
	if data, err := json.Marshal(connectedMsg); err == nil {
		select {
		case writeChan <- data:
		default:
			log.Warnf("MatchWSHandler: write channel full, cannot send MATCH_CONNECTED message to user %d for match %s", userID, matchID)
		}
	}
	m.Mu.Lock()
	connected := len(m.IO)
	m.Mu.Unlock()

	if connected == 2 {
		once := getMatchOnce(matchID)
		once.Do(func() {
			log.Infof("Both players connected. Starting PvP runtime for match %s", matchID)
			go startPvPRuntime(ctx, m)
		})
	}

	<-ctx.Done()
}
