package model

import (
	"fmt"

	"github.com/delta/arcadia-backend-v2/database"
)

func MigrateDB() {
	db := database.GetDB()

	for _, model := range []interface{}{
		// Include Models Here to Auto Migrate
		Admin{},
		Ability{},
		Avatar{},
		Auction{},
		Card{},
		Constant{},
		DeckCard{},
		Deck{},
		DungeonMaster{},
		DungeonReward{},
		Effect{},
		Element{},
		Lootbox{},
		GeneratedLootbox{},
		ChatMessage{},
		Report{},
		Minicon{},
		MatchHistory{},
		MarketState{},
		OwnedCard{},
		Region{},
		User{},
	} {
		if err := db.AutoMigrate(&model); err != nil {
			fmt.Printf("AutoMigrate failed for %T: %v\n", model, err)
			panic(err)
		}

	}
}
