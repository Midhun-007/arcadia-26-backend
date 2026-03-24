package npc_market

import (
	"math/rand"
	"time"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GenerateMarketState(db *gorm.DB, userID uint) (*model.MarketState, error) {
	type CardStats struct {
		ID            uint
		Type          core.CardType
		OwnedQuantity uint
	}
	var allCards []CardStats
	err := db.Table("cards").
		Select("cards.id, cards.type, COALESCE(owned_cards.quantity, 0) as owned_quantity").
		Joins("LEFT JOIN owned_cards ON owned_cards.card_id = cards.id AND owned_cards.player_id = ?", userID).
		Scan(&allCards).Error
	if err != nil {
		return nil, err
	}

	pickIds := func(targetType core.CardType) []int64 {
		var priorityPool []int64 
		var standardPool []int64 

		for _, c := range allCards { 
			if c.Type == targetType {
				limit := uint(4) 
				if c.Type == core.StrategyCard {
					limit = 2
				}
				if c.OwnedQuantity < limit {
					if c.OwnedQuantity <= 1 {
						priorityPool = append(priorityPool, int64(c.ID))
					} else {
						standardPool = append(standardPool, int64(c.ID))
					}
				}
			}
		}

		rand.Seed(time.Now().UnixNano())
		rand.Shuffle(len(priorityPool), func(i, j int) { priorityPool[i], priorityPool[j] = priorityPool[j], priorityPool[i] })
		rand.Shuffle(len(standardPool), func(i, j int) { standardPool[i], standardPool[j] = standardPool[j], standardPool[i] })

		result := []int64{}
		
		countP := 5
		if len(priorityPool) < 5 {
			countP = len(priorityPool)
		}
		result = append(result, priorityPool[:countP]...)

		remainingSlots := 8 - len(result)
		if len(standardPool) < remainingSlots {
			result = append(result, standardPool...)
		} else {
			result = append(result, standardPool[:remainingSlots]...)
		}
		
		if len(result) < 8 && len(priorityPool) > 5 {
			needed := 8 - len(result)
			available := len(priorityPool) - 5
			take := needed
			if available < needed {
				take = available
			}
			result = append(result, priorityPool[5 : 5+take]...)
		}

		return result
	}

	state := model.MarketState{
		UserID:          userID,
		StrategyCardID: pickIds(core.StrategyCard), 
		SupportCardID:  pickIds(core.SupportCard),
		MiniconCardID:  pickIds(core.MiniconCard),
		RefreshTime:       time.Now().Add(12 * time.Hour),
	}


	err = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"strategy_card_id", "support_card_id", "minicon_card_id", "refresh_time"}),
	}).Create(&state).Error

	if err != nil {
		return nil, err
	}

	return &state, nil
}