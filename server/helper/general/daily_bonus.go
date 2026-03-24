package helper

import (
	"log"
	"time"

	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

func DailyBonusUpdater(tx *gorm.DB, user *model.User) uint {
	dailyLoginBonus, err := GetConstant(model.DailyLoginBonus)
	log.Println("Daily login bonus:", dailyLoginBonus)

	if err != nil || dailyLoginBonus <= 0 {
		return 0
	}

	today := time.Now().Format("2006-01-02")

	if err := tx.Model(&model.User{}).
		Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"coins":      gorm.Expr("coins + ?", dailyLoginBonus),
			"last_login": today,
		}).Error; err != nil {
		return 0
	}

	// keep in-memory struct in sync
	user.Coins += uint(dailyLoginBonus)
	user.LastLogin = today

	return uint(dailyLoginBonus)
}
