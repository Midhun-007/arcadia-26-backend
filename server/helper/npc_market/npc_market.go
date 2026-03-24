package npc_market

import (
	"time"

	"github.com/delta/arcadia-backend-v2/server/core"
	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/model"
	"gorm.io/gorm"
)

var ExcludedCardIDs = []uint{0, 4, 7, 8, 9, 28}

func GetMarketInventory(db *gorm.DB, userID uint) (dto.MarketResponse, error) {
	var state model.MarketState
	err := db.Where("user_id = ? AND refresh_time > ?", userID, time.Now()).First(&state).Error

	if err != nil {
		newState, genErr := GenerateMarketState(db, userID)
		if genErr != nil {
			return nil, genErr
		}
		state = *newState
	}

	var marketCardID []int64
	marketCardID = append(marketCardID, state.StrategyCardID...)
	marketCardID = append(marketCardID, state.SupportCardID...)
	marketCardID = append(marketCardID, state.MiniconCardID...)

	if len(marketCardID) == 0 {
		return dto.MarketResponse{
			string(core.StrategyCard): {},
			string(core.SupportCard):  {},
			string(core.MiniconCard):  {},
		}, nil
	}
	response := dto.MarketResponse{
		string(core.StrategyCard): {},
		string(core.SupportCard):  {},
		string(core.MiniconCard):  {},
	}

	type QueryResult struct {
		model.Card
		OwnedQuantity uint `gorm:"column:owned_qty"`
	}
	var results []QueryResult

	err = db.Table("cards").
		Select("cards.*, COALESCE(owned_cards.quantity, 0) as owned_qty").
		Joins("LEFT JOIN owned_cards ON owned_cards.card_id = cards.id AND owned_cards.player_id = ?", userID).
		Where("cards.id IN ? AND cards.id NOT IN ?", marketCardID, ExcludedCardIDs). 
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	for _, item := range results {
		var limit uint
		switch item.Type {
		case core.StrategyCard:
			limit = 2
		case core.SupportCard:
			limit = 4
		default:
			limit = 2
		}

		if item.OwnedQuantity < limit {
			baseCardDTO := dto.ToCardDTO(item.Card, nil)

			marketItem := dto.MarketCardDTO{
				CardDTO:           baseCardDTO,
				Price:             CalculateCardPrice(item.Rarity),
				AvailableQuantity: limit - item.OwnedQuantity,
			}

			key := string(item.Type)
			response[key] = append(response[key], marketItem)
		}
	}

	return response, nil
}

func CalculateCardPrice(rarity core.Rarity) uint {
	switch rarity {
	case core.Common:
		return uint(core.PriceCommon)
	case core.Rare:
		return uint(core.PriceRare)
	case core.Legendary:
		return uint(core.PriceLegendary)
	default:
		return uint(core.PriceLegendary)
	}
}