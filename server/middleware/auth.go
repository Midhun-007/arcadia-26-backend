package middleware

import (
	"net/http"

	"github.com/delta/arcadia-backend-v2/config"
	"github.com/delta/arcadia-backend-v2/database"
	generalHelper "github.com/delta/arcadia-backend-v2/server/helper/general"
	userHelper "github.com/delta/arcadia-backend-v2/server/helper/user"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

//Checks and authenticates the token in protected routes

func Auth(c *gin.Context) {
	authHeader := c.Request.Header.Get("Authorization")
	token := ""

	if authHeader != "" && len(authHeader) >= 7 {
		token = authHeader
	} else {
		token = c.Query("token")

		token = "Bearer " + token
	}
	// If no token is found, return Unauthorized
	if token == "" {
		generalHelper.SendError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var isAdmin = false

	config := config.GetConfig()

	if token == config.Auth.AdminHeader {
		isAdmin = true
	}

	userID, err := userHelper.ValidateToken(token)
	if err != nil && !isAdmin {
		generalHelper.SendError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	fields := make(map[string]interface{})
	if isAdmin {
		c.Set("isAdmin", true)
		fields["is_admin"] = true
	} else {
		c.Set("userID", userID)
		fields["user_id"] = userID

		// Fetch username for enrichment
		db := database.GetDB()
		if u, err := userHelper.GetUser(db, userID); err == nil {
			fields["username"] = u.Username
			c.Set("username", u.Username)
		}
	}
	c.Request = c.Request.WithContext(utils.ContextWithFields(c.Request.Context(), fields))

	c.Next()
}
