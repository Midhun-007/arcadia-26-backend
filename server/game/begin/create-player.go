package begin

import (
	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/helper/user"
	"gorm.io/gorm"
)

// Create Player DTO
func CreatePlayer(tx *gorm.DB, playerID uint, isRed bool) (*dto.PlayerDTO, error) {

	user, err := user.GetUser(tx, playerID)
	if err != nil {
		return nil, err
	}

	playerDeck, err := CreateDeck(tx, user.CurrentDeckID, isRed)
	if err != nil {
		return nil, err
	}

	NextID := core.MaxDeckSize + 1
	if isRed {
		NextID += 100
	}

	player := &dto.PlayerDTO{
		ID:            user.ID,
		Name:          user.Username,
		Avatar:        user.Avatar,
		Trophies:      user.Trophies,
		CurrentDeckID: user.CurrentDeckID,

		NextEntityID:    	NextID,
		MaxMiniconSlots: 	core.MaxMiniconSlots,
		Board:           	make([]*dto.CardDTO, core.MaxMiniconSlots),

		MaxHandSize: 			core.MaxHandSize,
		Hand:        			[]*dto.CardDTO{},

		Deck:    					playerDeck,
		Discard: 					[]*dto.CardDTO{},

		Metadata:   			dto.MetadataDTO{},
		Dispatcher: 			[]*dto.JobDTO{},
	}
	player.ResetMetadata()

	return player, nil
}
