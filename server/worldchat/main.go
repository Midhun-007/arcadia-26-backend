package worldchat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	goaway "github.com/TwiN/go-away"
	ws "github.com/delta/arcadia-backend-v2/server/helper/websocket"
	logger "github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

var ErrAlreadyReported = errors.New("user already reported")

func WsHandler(hub *Hub, c *gin.Context) {
	log := logger.GetFunctionLogger("WsHandler")

	user, err := getUserFromContext(c)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	if user.IsBanned {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "You are banned from the chat. If you think this is a mistake, please contact us.",
		})
		return
	}

	conn, err := ws.GetUpgrader().Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.WithContext(c.Request.Context()).Error("Failed to set websocket upgrade: ", err)
		return
	}

	// Create context for routines
	ctx, cancel := context.WithCancel(c.Request.Context())

	client := &Client{
		id:         user.ID,
		username:   user.Username,
		conn:       conn,
		send:       make(chan []byte, 256),
		isBanned:   user.IsBanned,
		violations: user.Violations,
	}

	hub.register <- client

	// Channels for routines
	readChan := make(chan []byte, 256)

	// Start routines with WaitGroup
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		ws.ReadRoutine(ctx, conn, readChan)
	}()
	go func() {
		defer wg.Done()
		ws.WriteRoutine(ctx, conn, client.send)
	}()

	defer func() {
		// Clean up in reverse order:
		// 1. Cancel context to stop WriteRoutine (if running)
		// 2. Close connection to stop ReadRoutine (if running)
		// 3. Wait for routines to exit
		// 4. Unregister from hub
		cancel()
		client.Close()
		wg.Wait()
		hub.unregister <- client
	}()

	client.ResetWindow()

	// Main processing loop
	for {
		select {
		case raw, ok := <-readChan:
			if !ok {
				return
			}
			if client.IsBanned() {
				client.SendSystemMessage("You have been banned.")
				return
			}

			// Rate Limit Check
			action := client.CheckRateLimit()
			if action == ActionWarn {
				client.SendSystemMessage("You are sending too many messages. Please slow down.")
				// Increment violations in DB
				var currentViolations float64
				if v, err := IncrementViolations(client.id, 0.1); err == nil {
					client.SetViolations(v)
					currentViolations = v
				} else {
					currentViolations = client.GetViolations() + 0.1
					client.SetViolations(currentViolations) // Fallback
				}

				if currentViolations > float64(maxViolations) {
					log.WithContext(ctx).Warnf("rate limit exceeded (violation %.2f): %s. Banning user.\n", currentViolations, client.username)
					client.SendSystemMessage("Account banned due to excessive violations.")
					if err := BanUserByID(client.id); err != nil {
						log.WithContext(ctx).Errorf("Failed to ban user %s (id=%v): %v", client.username, client.id, err)
						client.SendSystemMessage("An internal error occurred while enforcing a moderation action. Please try again later.")
						return
					}
					client.SetBanned(true)

					select {
					case hub.disconnectUser <- client.id:
					default:
						log.WithContext(ctx).Warn("hub.disconnectUser channel full, skipping disconnect request")
					}
					return

				}
				continue
			}

			var msg Message
			if err := json.Unmarshal(raw, &msg); err != nil {
				log.WithContext(ctx).Warnf("Error unmarshalling message: %v", err)
				continue
			}

			// Overwrite the sender and userID with the client's information from the database
			msg.UserID = client.id
			msg.Sender = client.username

			msg.Text = sanitizeText(msg.Text)
			if err := validateMessage(msg); err != nil {
				log.WithContext(ctx).Warn("Invalid message: ", err)
				client.SendSystemMessage("Invalid message: " + err.Error())
				continue
			}

			if goaway.IsProfane(msg.Text) {
				log.WithContext(ctx).Warnf("Profanity detected from %s. Message: %s", client.username, msg.Text)

				// Increment violations in DB
				var currentViolations float64
				if v, err := IncrementViolations(client.id, 1.0); err == nil {
					client.SetViolations(v)
					currentViolations = v
				} else {
					currentViolations = client.GetViolations() + 1.0
					client.SetViolations(currentViolations) // Fallback
				}

				client.SendSystemMessage("Please use appropriate language. This kind of behavior will result in a ban.")

				if currentViolations > float64(maxViolations) {
					log.WithContext(ctx).Warnf("Profanity violation limit exceeded: %.2f. Banning user.\n", currentViolations)
					client.SendSystemMessage("Your account has been banned due to excessive violations.")
					client.SendSystemMessage("Please contact us if you think this is a mistake.")
					_ = BanUserByID(client.id)
					client.SetBanned(true)
					select {
					case hub.disconnectUser <- client.id:
					default:
						log.WithContext(ctx).Warn("hub.disconnectUser channel full, skipping disconnect request")
					}
					return
				}
				continue
			}

			msg.Timestamp = time.Now().UnixMilli()

			clean, err := json.Marshal(msg)
			if err != nil {
				log.WithContext(ctx).Errorf("Error marshalling message: %v", err)
				continue
			}

			select {
			case hub.broadcast <- clean:
			default:
				log.WithContext(ctx).Warn("hub broadcast full")
			}
		case <-ctx.Done():
			return
		}
	}
}
