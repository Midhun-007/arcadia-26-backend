package middleware

import (
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
)

func ContextEnricher() gin.HandlerFunc {
	return func(c *gin.Context) {
		fields := map[string]interface{}{
			"ip":         c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}
		c.Request = c.Request.WithContext(utils.ContextWithFields(c.Request.Context(), fields))
		c.Next()
	}
}