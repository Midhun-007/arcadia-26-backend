package main

import (
	"time"

	"github.com/delta/arcadia-backend-v2/config"
	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server"

	// "github.com/delta/arcadia-backend-v2/test"

	"github.com/delta/arcadia-backend-v2/server/game/begin"
	"github.com/delta/arcadia-backend-v2/server/game/resolvers"
	"github.com/delta/arcadia-backend-v2/server/score"

	"github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/delta/arcadia-backend-v2/server/controller/auction"
)

func startAuctionSettlementWorker() {
	go func() {
		for {
			controller.SettleExpiredAuctions()
			time.Sleep(time.Minute)
		}
	}()
}

func main() {
	config.InitConfig()
	utils.InitLogger()

	database.ConnectMySQLdb()

	model.MigrateDB()

	// Register Minicons to HookMap
	resolvers.RegisterHooks()

	// Add Bridge Resolvers to Registry
	resolvers.InitRegistry()
	score.InitScoreRegistry()

	db := database.GetDB()
	// Get Minicons that are Creatable
	if err := begin.GetTokens(db); err != nil {
		utils.Critical("Error While Fetching Creatable Tokens: ", err)
	} else {
		utils.Logger.Infoln("Successfully Fetched Creatable Tokens")
	}

	// Get Effects
	if err := begin.GetEffects(db); err != nil {
		utils.Critical("Error While Fetching Effects : ", err)
	} else {
		utils.Logger.Infoln("Successfully Fetched Effects")
	}

	err := helper.InitConstants(db)
	if err != nil {
		utils.Logger.Errorln("Error while Initializing Constants. Error: ", err)
	} else {
		utils.Logger.Infoln("Successfully Initialized Constant")
	}

	startAuctionSettlementWorker()

	server.Run()

}
