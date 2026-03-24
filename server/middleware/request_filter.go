package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/delta/arcadia-backend-v2/config"
	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	userHelper "github.com/delta/arcadia-backend-v2/server/helper/user"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

// BrowserOnly handles automated request detection and optional blocking
func BrowserOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		conf := config.GetConfig()
		path := c.Request.URL.Path
		method := c.Request.Method

		// Allow Ping and Swagger docs
		if path == "/" || strings.Contains(path, "docs") || strings.Contains(path, "swagger") {
			c.Next()
			return
		}

		ua := c.Request.UserAgent()
		origin := c.Request.Header.Get("Origin")
		secFetch := c.Request.Header.Get("Sec-Fetch-Mode")

		lowUA := strings.ToLower(ua)
		isAutomated := false

		// Detection Logic
		if strings.Contains(lowUA, "curl") || strings.Contains(lowUA, "postman") || strings.Contains(lowUA, "python-requests") {
			isAutomated = true
		}
		if method != "GET" && origin == "" && secFetch == "" {
			isAutomated = true
		}

		if isAutomated {
			// Extract User if possible for the message
			username := "Traveller"
			authHeader := c.Request.Header.Get("Authorization")
			token := ""

			if authHeader != "" && len(authHeader) >= 7 {
				token = authHeader
			} else {
				token = c.Query("token")
				if token != "" {
					token = "Bearer " + token
				}
			}

			if token != "" {
				// We manually validate here because this middleware runs BEFORE Auth
				if userID, err := userHelper.ValidateToken(token); err == nil {
					db := database.GetDB()
					if u, err := userHelper.GetUser(db, userID); err == nil {
						username = u.Username
					}
				}
			}

			// Add a flag to context so LoggerMiddleware and Hooks know this was automated
			c.Request = c.Request.WithContext(utils.ContextWithFields(c.Request.Context(), map[string]interface{}{
				"is_automated_tool": true,
				"detected_ua":       ua,
				"user_monitor":      username,
			}))

			// ALWAYS Log the attempt to Discord (via the hook), even if we block it.
			// The hook will handle throttling.
			utils.Logger.WithContext(c.Request.Context()).Warnf("Automated tool detected. User: %s", username)

			if conf.Discord.BlockAutomated {
				message := fmt.Sprintf("Hello %s, we see your persistence. You can achieve your goals if you try a little harder, but please remember that everything you do here is logged. Welcome to the dark side.", username)
				helper.SendError(c, http.StatusForbidden, message)
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
