package server

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/delta/arcadia-backend-v2/config"
	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/helper/player"
	"github.com/delta/arcadia-backend-v2/server/router"

	"github.com/delta/arcadia-backend-v2/utils"
)

func Run() {
	config := config.GetConfig()

	// Initialize all the routes
	router.Init()
	db := database.GetDB()
	if err := helper.InitConstants(db); err != nil {
		utils.Logger.Fatal("Failed to init constants:", err)
	}

	utils.Logger.Println("Server started")
	// Get the current time

	player.NewActivePlayersManager()

	server := http.Server{
		Addr:    config.Host + ":" + strconv.FormatUint(uint64(config.Port), 10),
		Handler: router.Router,
	}

	// To Gracefully shutdown https://gin-gonic.com/docs/examples/graceful-restart-or-stop/
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Logger.Printf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	utils.Logger.Info("Shutdown Server ...")

	// Timeout of 2s
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		utils.Logger.Infof("Server Shutdown:%s", err)
	}

	<-ctx.Done()
	utils.Logger.Infof("Timeout of %ds\n", 2)

	utils.Logger.Info("Server exiting")
}