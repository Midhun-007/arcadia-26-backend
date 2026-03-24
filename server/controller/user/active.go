package controller

import (
	"context"
	"encoding/json"
	"net/http"

	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/helper/player"
	ws "github.com/delta/arcadia-backend-v2/server/helper/websocket"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// TODO: Change in production
	CheckOrigin: func(r *http.Request) bool {
		// TODO: Fix Allow all origins
		return true
	},
}

// Enum for challenge types
type ChallengeType int

const (
	ChallengeRequest ChallengeType = iota
	ChallengeAccept
	ChallengeReject
)

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Structs for challenge request and response
type ChallengeReq struct {
	Challengetype ChallengeType `json:"challengetype"`
	UserID        uint          `json:"userid"`
}

type LineupObject struct {
	Lineup []uint `json:"lineup"`
}

type ChallengeFormat struct {
	Challengetype ChallengeType `json:"challengetype"`
	Challenger    uint          `json:"challenger"`
	Challengee    uint          `json:"challengee"`
}

type ChallengeResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func HandleActivePlayer(c *gin.Context) {
	log := utils.GetControllerLogger("api/user/ws [GET]")
	userID := c.GetUint("userID")
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.WithContext(c.Request.Context()).Error("Failed to upgrade connection", err)
		helper.SendError(c, http.StatusInternalServerError, "Error connecting to server")
		return
	}

	readChannel := make(chan []byte)
	writeChannel := make(chan []byte)
	newPlayer := &player.Player{
		UserId:       userID,
		ReadChannel:  readChannel,
		WriteChannel: writeChannel,
	}
	player.ActivePlayersManager.AddPlayer(newPlayer)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer conn.Close()
		ws.ReadRoutine(ctx, conn, readChannel)

		cancel()
		player.ActivePlayersManager.RemovePlayer(userID)
		BroadcastActivePlayers()

		log.Infof("User %d disconnected", userID)
	}()
	go ws.WriteRoutine(ctx, conn, writeChannel)

	go handlePlayerData(newPlayer)
	BroadcastActivePlayers()

}
