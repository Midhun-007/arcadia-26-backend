package match

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/engine"
	"github.com/delta/arcadia-backend-v2/server/game/begin"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	ws "github.com/delta/arcadia-backend-v2/server/helper/websocket"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
)

func DungeonWSHandler(c *gin.Context) {
	log := utils.GetFunctionLogger("DungeonWSHandler")

	userID, ok := c.MustGet("userID").(uint)
	if !ok {
		log.Error("userID not found in context")
		helper.SendError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	dungeonIDInt, err := strconv.Atoi(c.Param("dungeonID"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid dungeonID"})
		return
	}
	dungeonID := uint(dungeonIDInt)

	conn, err := ws.GetUpgrader().Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Errorf("upgrade error: %v", err)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer conn.Close()

	db := database.GetDB()
	var currentUser model.User
	if err := db.First(&currentUser, userID).Error; err != nil {
		log.Errorf("user load error: %v", err)
		return
	}

	var DungeonMaster model.DungeonMaster
	if err := db.Preload("User").Where("dungeon_id=?", dungeonID).First(&DungeonMaster).Error; err != nil {
		utils.Criticalf("dungeon master load error: %v for Dungeon Master %d", err, dungeonID)
		return
	}

	log.Infof(
		"Matched %s (Trophies: %d) vs %s (Trophies: %d)",
		currentUser.Username,
		currentUser.Trophies,
		DungeonMaster.User.Username,
		DungeonMaster.User.Trophies,
	)

	tx := db.Begin()
	gameState, err := begin.CreateGameState(tx, currentUser.ID, DungeonMaster.UserID)
	if err != nil {
		tx.Rollback()
		utils.Criticalf("create gamestate error: %v", err)
		return
	}
	tx.Commit()
	matchID := NextMatchID()

	match := CreateMatch(
		matchID,
		&currentUser,
		&DungeonMaster.User,
		&gameState,
		core.SinglePlayer,
	)

	Manager.AddMatch(match)
	defer Manager.RemoveMatch(match.MatchID)

	readChan := make(chan []byte, 16)
	writeChan := make(chan []byte, 16)

	if err := match.AttachIO(userID, dto.MatchIO{Input: readChan, Output: writeChan}); err != nil {
		log.Errorf("attach io error: %v", err)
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

	err = engine.TCGEngine(ctx, Manager, match, readChan, writeChan)
	if err != nil {
		log.WithContext(ctx).WithField("is_critical", true).Errorf("engine error: %v", err)

		// Send friendly error message
		errMsg := map[string]string{
			"type":    "ERROR",
			"message": "Something broke on our end.. we are fixing it",
		}
		if data, e := json.Marshal(errMsg); e == nil {
			// Try to send, but don't block if buffer is full
			select {
			case writeChan <- data:
			default:
				log.Warn("writeChan full, could not send error message")
			}
		}
	}
	close(writeChan)
	wg.Wait()
}
