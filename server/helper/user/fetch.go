package user

import (
	"errors"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

func GetUser(tx *gorm.DB, playerID uint) (dto.UserDTO, error) {
	var player model.User
	err := tx.Preload("Avatar").First(&player, playerID).Error

	if err != nil {
		return dto.UserDTO{}, errors.New("failed to retrieve user")
	}
	return dto.UserDTO{
		ID:            player.ID,
		LastLogin:     player.LastLogin,
		CurrentDeckID: player.CurrentDeckID,
		Username:      player.Username,
		Trophies:      player.Trophies,
		XP:            player.XP,
		Coins:         player.Coins,
		ReferralCode:  player.ReferralCode,

		Email:        player.Email,
		Name:         player.Name,
		FormFilled:   player.FormFilled,
		College:      player.College,
		Contact:      player.Contact,
		Avatar:       dto.ToAvatarDTO(player.Avatar),
		IsFirstLogin: player.IsFirstLogin,
	}, nil
}
