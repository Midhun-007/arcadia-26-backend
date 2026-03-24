package ws

import (
	"log"
	"net/http"

	"github.com/delta/arcadia-backend-v2/config"
	"github.com/gorilla/websocket"
)

var upgrader *websocket.Upgrader

func InitUpgrader() {
	cfg := config.GetConfig()

	var checkOrigin func(r *http.Request) bool

	if cfg.AllowedOrigins == "*" {
		checkOrigin = func(r *http.Request) bool {
			return true
		}
	} else if cfg.AllowedOrigins != "" {
		checkOrigin = func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == cfg.AllowedOrigins
		}
	} else {
		checkOrigin = nil
	}

	upgrader = &websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     checkOrigin,
	}
	log.Println("Websocket Upgrader Initialized")
}

func GetUpgrader() *websocket.Upgrader {
	if upgrader == nil {
		InitUpgrader()
	}
	return upgrader
}
