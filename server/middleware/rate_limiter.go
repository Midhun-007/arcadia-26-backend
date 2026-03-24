package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	ratelimit "github.com/JGLTechnologies/gin-rate-limit"
	"github.com/delta/arcadia-backend-v2/config"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/gin-gonic/gin"
)

func ipKeyFunc(c *gin.Context) string {
	return c.ClientIP()
}

func userKeyFunc(c *gin.Context) string {
	if userID, exists := c.Get("userID"); exists {
		return strconv.FormatUint(uint64(userID.(uint)), 10)
	}
	return c.ClientIP() // Should not happen if used after Auth
}

func errorHandler(c *gin.Context, info ratelimit.Info) {
	helper.SendError(c, http.StatusTooManyRequests, fmt.Sprint("Too many requests, please try again later. ", info))
}

// IPRateLimiter protects against global IP-based spam
func IPRateLimiter() gin.HandlerFunc {
	limit := config.GetConfig().IPRateLimit
	if limit <= 0 {
		limit = 10
	}

	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Second,
		Limit: limit,
	})
	return ratelimit.RateLimiter(store, &ratelimit.Options{
		ErrorHandler: errorHandler,
		KeyFunc:      ipKeyFunc,
	})
}

// UserRateLimiter protects against authenticated user spam (should be used after Auth)
func UserRateLimiter() gin.HandlerFunc {
	limit := config.GetConfig().UserRateLimit
	if limit <= 0 {
		limit = 3
	}

	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Second,
		Limit: limit,
	})
	return ratelimit.RateLimiter(store, &ratelimit.Options{
		ErrorHandler: errorHandler,
		KeyFunc:      userKeyFunc,
	})
}
