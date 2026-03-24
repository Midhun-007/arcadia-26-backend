package controller

import (
	"encoding/json"
	"log"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/helper/player"
	"gorm.io/gorm"
)

type ActiveUser struct {
	gorm.Model
	ID        uint   `gorm:"column:id" json:"id"`
	Username  string `gorm:"column:username" json:"username"`
	ImageLink string `gorm:"column:image_link" json:"imageUrl"`

	Email      string `gorm:"required;unique"`
	Name       string `gorm:"required;"`
	FormFilled bool   `gorm:"default:false;"`
	College    string `gorm:"default:null;"`
	Contact    string `gorm:"default:null;"`
}

func GetUsername(userIds []uint) []ActiveUser {
	var db = database.GetDB()
	var activeUsers []ActiveUser

	err := db.Table("users").
		Joins("LEFT JOIN avatars ON users.avatar_id = avatars.id").
		Select("users.id, users.username, avatars.image_link").
		Where("users.id IN ?", userIds).
		Scan(&activeUsers).Error

	if err != nil {
		log.Println("Error while fetching active users. Error: ", err)
		return nil
	}

	return activeUsers
}

func GetAllActiveUsers() []ActiveUser {
	players := player.ActivePlayersManager.GetAllPlayers()
	userIds := make([]uint, len(players))
	for i, p := range players {
		userIds[i] = p.UserId
	}
	return GetUsername(userIds)
}

func BroadcastActivePlayers() {
	activeUsers := GetAllActiveUsers()
	message, err := json.Marshal(map[string]interface{}{
		"type":    "activePlayers",
		"payload": map[string]interface{}{"users": activeUsers},
	})
	log.Println(activeUsers)
	if err != nil {
		log.Println("Failed to marshal message:", err)
		return
	}
	
	players := player.ActivePlayersManager.GetAllPlayers()
	for _, p := range players {
		select {
		case p.WriteChannel <- message:
		default:
			log.Printf("Failed to send message to player %d", p.UserId)
		}
	}
}
