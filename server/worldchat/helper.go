package worldchat

import (
	"errors"
	"strings"
	"time"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/model"
	logger "github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
	"gorm.io/gorm"
)

var policy = bluemonday.StrictPolicy()

func sanitizeText(input string) string {
	return policy.Sanitize(input)
}

func validateMessage(m Message) error {
	log := logger.GetFunctionLogger("WorldChatHelper")
	log.Infoln(m)

	if strings.TrimSpace(m.Text) == "" {
		return errors.New("You cannot send empty messages")
	}
	if len(m.Text) > 200 {
		return errors.New("You cannot send messages longer than 200 characters")
	}

	return nil

}

func ReportUser(reporterID uint, reporter string, reportedID uint, reported string, reason string) error {
	db := database.GetDB()
	report := model.Report{
		ReporterID: reporterID,
		Reporter:   reporter,
		ReportedID: reportedID,
		Reported:   reported,
		Reason:     reason,
	}

	return db.Create(&report).Error
}

func GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	db := database.GetDB()
	err := db.
		Where("id = ?", userID).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func getUserFromContext(c *gin.Context) (*model.User, error) {
	rawUserID, ok := c.Get("userID")
	if !ok {
		return nil, errors.New("unauthorized (missing userID in context)")
	}
	userID, ok := rawUserID.(uint)
	if !ok {
		return nil, errors.New("invalid user id type")
	}

	user, err := GetUserByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func saveMessage(m Message) error {
	db := database.GetDB()

	msg := model.ChatMessage{
		UserID:    m.UserID,
		Username:  m.Sender,
		Content:   m.Text,
		CreatedAt: time.UnixMilli(m.Timestamp).UTC(),
	}

	return db.Create(&msg).Error
}

func GetReportsCountByUserID(userID uint) (int64, error) {
	var count int64
	db := database.GetDB()
	err := db.Model(&model.Report{}).
		Where("reported_id = ?", userID).
		Count(&count).Error
	return count, err

}

func IncrementViolations(userID uint, amount float64) (float64, error) {
	db := database.GetDB()

	// increment
	err := db.Model(&model.User{}).
		Where("id = ?", userID).
		UpdateColumn("violations", gorm.Expr("violations + ?", amount)).
		Error

	if err != nil {
		return 0, err
	}

	// fetch updated value
	var user model.User
	err = db.Select("violations").First(&user, userID).Error

	return user.Violations, err
}

func StartChatPersistenceWorker(PersistChan <-chan Message) {
	log := logger.GetFunctionLogger("ChatPersistenceWorker")
	for msg := range PersistChan {
		if err := saveMessage(msg); err != nil {

			log.Errorf("failed to persist chat message: %v\n", err)
		}
	}
}

func BanUserByID(userID uint) error {
	db := database.GetDB()
	return db.Model(&model.User{}).Where("id = ?", userID).Update("is_banned", true).Error
}

func CloseUserConnectionsByID(hub *Hub, userID uint) {
	hub.disconnectUser <- userID
}
