package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/dto"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/server/runtime"
	"github.com/delta/arcadia-backend-v2/server/worldchat"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GetProfileResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	College  string `json:"college"`
	Contact  string `json:"contact"`
	Trophies uint   `json:"trophies"`
	XP       uint   `json:"xp"`
	Coins    uint   `json:"coins"`

	LastLogin string `json:"lastLogin"`
}

func GetUserByIDGET(c *gin.Context) {
	userIDStr := c.Query("userID")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "userID is required",
		})
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid userID",
		})
		return
	}

	db := database.GetDB()

	var user model.User
	if err := db.
		Where("id = ?", userID).
		Where("deleted_at IS NULL").
		First(&user).Error; err != nil {

		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}
	res := GetProfileResponse{
		ID:       user.ID,
		Username: user.Username,
		Name:     user.Name,
		Email:    user.Email,
		College:  user.College,
		Contact:  user.Contact,
		Trophies: user.Trophies,
		XP:       user.XP,
		Coins:    user.Coins,

		LastLogin: user.LastLogin,
	}
	// 🔒 safe response
	helper.SendResponse(c, http.StatusOK, res)
}
func LoadChatMessagesGET(c *gin.Context) {
	var log = utils.GetFunctionLogger("LoadChatMessagesGET")
	db := database.GetDB()

	// Read lastMessageID from query param
	lastIDStr := c.Query("lastMessageID")

	var lastMessageID uint = 0
	if lastIDStr != "" {
		if parsed, err := strconv.ParseUint(lastIDStr, 10, 64); err == nil {
			lastMessageID = uint(parsed)
		}
	}

	var messages []model.ChatMessage

	if err := db.
		Where("id > ?", lastMessageID).
		Order("id asc").
		Limit(50).
		Find(&messages).Error; err != nil {

		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error fetching chat messages",
		})
		return
	}
	resp := make([]dto.ChatMessageDTO, 0, len(messages))
	for _, m := range messages {
		resp = append(resp, dto.ChatMessageDTO{
			UserID:    m.UserID,
			Sender:    m.Username,
			Text:      m.Content,
			Timestamp: m.CreatedAt.Unix(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": resp,
	})
}
func ReportUser(c *gin.Context) {
	// get userID from query
	userIDStr := c.Query("userID")
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "missing userID in query",
		})
		return
	}

	userID64, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid userID",
		})
		return
	}

	reporterID := uint(userID64)

	// parse body
	var req dto.UserReportDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// create report
	if err := worldchat.ReportUser(
		reporterID,
		req.Reporter,
		req.ReportedID,
		req.Reported,
		req.Reason,
	); err != nil {
		if errors.Is(err, worldchat.ErrAlreadyReported) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "you have already reported this user",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not report user",
		})
		return
	}

	reportCount, err := worldchat.GetReportsCountByUserID(req.ReportedID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not fetch report count",
		})
		return
	}

	if reportCount >= 5 {

		err := worldchat.BanUserByID(req.ReportedID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not ban user",
			})
			return
		}
		worldchat.CloseUserConnectionsByID(runtime.WorldChatHub, req.ReportedID)
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "user reported successfully",
	})
}

func WorldChatWebSocket(c *gin.Context) {
	worldchat.WsHandler(runtime.WorldChatHub, c)
}
