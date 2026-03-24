package middleware

import (
	"time"

	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func LoggerMiddleware(c *gin.Context) {
	begin := time.Now()

	c.Next()

	end := time.Now()

	status := c.Writer.Status()

	var level logrus.Level = logrus.InfoLevel

	if status >= 400 {
		level = logrus.WarnLevel
	}

	if status >= 500 {
		level = logrus.ErrorLevel
	}

	// Identify request type
	ua := c.Request.UserAgent()
	origin := c.Request.Header.Get("Origin")
	secFetch := c.Request.Header.Get("Sec-Fetch-Mode")
	
	isGenuine := false
	if origin != "" || secFetch != "" {
		isGenuine = true
	}

	requestType := "Automated (curl/postman)"
	if isGenuine {
		requestType = "Genuine (Browser)"
	}

	utils.Logger.WithFields(logrus.Fields{
		"ip":           c.ClientIP(),
		"method":       c.Request.Method,
		"path":         c.Request.URL.Path,
		"status":       status,
		"duration":     end.Sub(begin),
		"user_agent":   ua,
		"request_type": requestType,
	}).Log(level, "Request")
}
